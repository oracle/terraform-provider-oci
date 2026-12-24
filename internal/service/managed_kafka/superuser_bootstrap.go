package managed_kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/oracle/oci-go-sdk/v65/common"
	"github.com/oracle/oci-go-sdk/v65/managedkafka"
	"github.com/oracle/oci-go-sdk/v65/vault"
)

// The caller owns persistence. A new operation must be saved before dispatch.
type kafkaBootstrapProvider interface {
	KafkaClusterClient() *managedkafka.KafkaClusterClient
	VaultsClient() *vault.VaultsClient
	LoadKafkaBootstrap(context.Context) (string, error)
	SaveKafkaBootstrap(context.Context, string, string) error
}

type kafkaBootstrapAttempt struct {
	Cluster     string    `json:"cluster"`
	Secret      string    `json:"secret"`
	Compartment string    `json:"compartment"`
	Token       string    `json:"token"`
	Started     time.Time `json:"started"`
	ETag        string    `json:"etag,omitempty"`
	Baseline    int64     `json:"baseline"`
	WorkRequest string    `json:"workRequest,omitempty"`
}

// Keep a margin below the OCI retry-token lifetime.
const kafkaBootstrapRetryWindow = 23 * time.Hour

func ensureKafkaSuperuser(ctx context.Context, provider kafkaBootstrapProvider, cluster, secret, compartment string, now time.Time) error {
	if cluster == "" || secret == "" || compartment == "" {
		return fmt.Errorf("Kafka bootstrap requires the cluster, secret and secret compartment IDs")
	}
	saved, err := provider.LoadKafkaBootstrap(ctx)
	if err != nil {
		return err
	}
	var attempt kafkaBootstrapAttempt
	if saved != "" {
		if err := json.Unmarshal([]byte(saved), &attempt); err != nil ||
			attempt.Token == "" || attempt.Started.IsZero() || attempt.Started.After(now) || attempt.Baseline < 1 ||
			attempt.Cluster != cluster || attempt.Secret != secret || attempt.Compartment != compartment {
			return fmt.Errorf("saved Kafka bootstrap attempt is invalid or targets different inputs")
		}
	}
	kafka := provider.KafkaClusterClient()
	observed, err := kafka.GetKafkaCluster(ctx, managedkafka.GetKafkaClusterRequest{KafkaClusterId: &cluster})
	if err != nil {
		return fmt.Errorf("observe Kafka cluster before bootstrap: %w", err)
	}
	observedSecret := stringValue(observed.SecretId)
	if observedSecret != "" && observedSecret != secret {
		return fmt.Errorf("Kafka cluster already references a different superuser secret")
	}
	if saved != "" && attempt.WorkRequest != "" {
		work, err := kafka.GetWorkRequest(ctx, managedkafka.GetWorkRequestRequest{WorkRequestId: &attempt.WorkRequest})
		if err != nil {
			return fmt.Errorf("observe saved Kafka bootstrap work request: %w", err)
		}
		if work.OperationType != managedkafka.OperationTypeEnableSuperuser {
			return fmt.Errorf("saved Kafka bootstrap work request is not an enable operation")
		}
		switch work.Status {
		case managedkafka.OperationStatusSucceeded:
			if observedSecret != secret || observed.LifecycleState != managedkafka.KafkaClusterLifecycleStateActive {
				return fmt.Errorf("waiting for Kafka cluster to report the enabled superuser")
			}
			version, err := kafkaCurrentSecretVersion(ctx, provider.VaultsClient(), secret)
			if err != nil {
				return err
			}
			if *version.VersionNumber <= attempt.Baseline {
				return fmt.Errorf("waiting for the generated Kafka credential to become current")
			}
			return nil
		case managedkafka.OperationStatusFailed, managedkafka.OperationStatusCanceled:
			return fmt.Errorf("Kafka bootstrap work request ended in %s; review before retrying", work.Status)
		default:
			return fmt.Errorf("waiting for Kafka bootstrap work request")
		}
	}
	if observedSecret == secret {
		if observed.LifecycleState != managedkafka.KafkaClusterLifecycleStateActive {
			return fmt.Errorf("waiting for the enabled Kafka cluster to become active")
		}
		version, err := kafkaCurrentSecretVersion(ctx, provider.VaultsClient(), secret)
		if err != nil {
			return err
		}
		if saved != "" && *version.VersionNumber <= attempt.Baseline {
			return fmt.Errorf("waiting for the generated Kafka credential to become current")
		}
		return verifyKafkaEnableHistory(ctx, kafka, cluster, version)
	}
	if observed.LifecycleState != managedkafka.KafkaClusterLifecycleStateActive {
		return fmt.Errorf("waiting for the Kafka cluster to become active")
	}
	if saved == "" {
		version, err := kafkaCurrentSecretVersion(ctx, provider.VaultsClient(), secret)
		if err != nil {
			return err
		}
		attempt = kafkaBootstrapAttempt{
			Cluster: cluster, Secret: secret, Compartment: compartment,
			Token: common.RetryToken(), Started: now, ETag: stringValue(observed.Etag), Baseline: *version.VersionNumber,
		}
		saved, err = persistKafkaBootstrap(ctx, provider, "", attempt)
		if err != nil {
			return err
		}
	}
	if now.Sub(attempt.Started) >= kafkaBootstrapRetryWindow {
		return fmt.Errorf("Kafka bootstrap attempt expired with an unknown outcome; review before retrying")
	}
	request := managedkafka.EnableSuperuserRequest{
		KafkaClusterId: &cluster, OpcRetryToken: &attempt.Token,
		EnableSuperuserDetails: managedkafka.EnableSuperuserDetails{SecretId: &secret, CompartmentId: &compartment},
	}
	if attempt.ETag != "" {
		request.IfMatch = &attempt.ETag
	}
	response, err := kafka.EnableSuperuser(ctx, request)
	if err != nil {
		return fmt.Errorf("submit Kafka bootstrap with the saved retry token: %w", err)
	}
	attempt.WorkRequest = stringValue(response.OpcWorkRequestId)
	if attempt.WorkRequest == "" {
		return fmt.Errorf("OCI did not return a Kafka bootstrap work request")
	}
	if _, err := persistKafkaBootstrap(ctx, provider, saved, attempt); err != nil {
		return err
	}
	return fmt.Errorf("waiting for Kafka bootstrap work request")
}

func persistKafkaBootstrap(ctx context.Context, provider kafkaBootstrapProvider, previous string, attempt kafkaBootstrapAttempt) (string, error) {
	data, err := json.Marshal(attempt)
	if err != nil {
		return "", err
	}
	return string(data), provider.SaveKafkaBootstrap(ctx, previous, string(data))
}

func stringValue(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func kafkaCurrentSecretVersion(ctx context.Context, client *vault.VaultsClient, secret string) (vault.SecretVersionSummary, error) {
	request := vault.ListSecretVersionsRequest{SecretId: &secret}
	for {
		response, err := client.ListSecretVersions(ctx, request)
		if err != nil {
			return vault.SecretVersionSummary{}, fmt.Errorf("inspect Kafka credential version metadata: %w", err)
		}
		for _, version := range response.Items {
			for _, stage := range version.Stages {
				if stage == vault.SecretVersionSummaryStagesCurrent && version.VersionNumber != nil && *version.VersionNumber > 0 && version.TimeCreated != nil {
					return version, nil
				}
			}
		}
		if stringValue(response.OpcNextPage) == "" {
			return vault.SecretVersionSummary{}, fmt.Errorf("waiting for a current Kafka credential version")
		}
		request.Page = response.OpcNextPage
	}
}

// The cluster's binding is necessary for adoption, and a successful enable
// with a current credential rules out adopting the initial placeholder.
func verifyKafkaEnableHistory(ctx context.Context, client *managedkafka.KafkaClusterClient, cluster string, version vault.SecretVersionSummary) error {
	request := managedkafka.ListWorkRequestsRequest{ResourceId: &cluster}
	for {
		response, err := client.ListWorkRequests(ctx, request)
		if err != nil {
			return fmt.Errorf("inspect Kafka superuser work requests: %w", err)
		}
		for _, work := range response.Items {
			switch work.OperationType {
			case managedkafka.OperationTypeEnableSuperuser:
				if work.Status == managedkafka.OperationStatusSucceeded && work.TimeAccepted != nil && !version.TimeCreated.Before(work.TimeAccepted.Time) {
					return nil
				}
				return fmt.Errorf("waiting for a successful Kafka enable and its current credential")
			case managedkafka.OperationTypeDisableSuperuser:
				return fmt.Errorf("latest Kafka superuser operation is a disable; review before retrying")
			}
		}
		if stringValue(response.OpcNextPage) == "" {
			return fmt.Errorf("cannot verify a successful Kafka superuser enable; review before retrying")
		}
		request.Page = response.OpcNextPage
	}
}
