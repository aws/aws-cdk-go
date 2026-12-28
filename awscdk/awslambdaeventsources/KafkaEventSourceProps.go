package awslambdaeventsources

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awskms"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslambda"
	"github.com/aws/aws-cdk-go/awscdk/v2/awssecretsmanager"
)

// Properties for a Kafka event source.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//   import "github.com/aws/aws-cdk-go/awscdk"
//   import "github.com/aws/aws-cdk-go/awscdk"
//   import "github.com/aws/aws-cdk-go/awscdk"
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var eventSourceDlq IEventSourceDlq
//   var filters interface{}
//   var key Key
//   var schemaRegistry ISchemaRegistry
//   var secret Secret
//
//   kafkaEventSourceProps := &KafkaEventSourceProps{
//   	Topic: jsii.String("topic"),
//
//   	// the properties below are optional
//   	BatchSize: jsii.Number(123),
//   	BisectBatchOnError: jsii.Boolean(false),
//   	ConsumerGroupId: jsii.String("consumerGroupId"),
//   	Enabled: jsii.Boolean(false),
//   	FilterEncryption: key,
//   	Filters: &[]map[string]interface{}{
//   		map[string]interface{}{
//   			"filtersKey": filters,
//   		},
//   	},
//   	LogLevel: awscdk.Aws_lambda.EventSourceMappingLogLevel_INFO,
//   	MaxBatchingWindow: cdk.Duration_Minutes(jsii.Number(30)),
//   	MaxRecordAge: cdk.Duration_*Minutes(jsii.Number(30)),
//   	MetricsConfig: &MetricsConfig{
//   		Metrics: &[]MetricType{
//   			awscdk.*Aws_lambda.MetricType_EVENT_COUNT,
//   		},
//   	},
//   	OnFailure: eventSourceDlq,
//   	ProvisionedPollerConfig: &ProvisionedPollerConfig{
//   		MaximumPollers: jsii.Number(123),
//   		MinimumPollers: jsii.Number(123),
//   		PollerGroupName: jsii.String("pollerGroupName"),
//   	},
//   	ReportBatchItemFailures: jsii.Boolean(false),
//   	RetryAttempts: jsii.Number(123),
//   	SchemaRegistryConfig: schemaRegistry,
//   	Secret: secret,
//   	StartingPosition: awscdk.*Aws_lambda.StartingPosition_TRIM_HORIZON,
//   	StartingPositionTimestamp: jsii.Number(123),
//   }
//
type KafkaEventSourceProps struct {
	// The largest number of records that AWS Lambda will retrieve from your event source at the time of invoking your function.
	//
	// Your function receives an
	// event with all the retrieved records.
	//
	// Valid Range:
	// * Minimum value of 1
	// * Maximum value of:
	//   * 1000 for `DynamoEventSource`
	// * 10000 for `KinesisEventSource`, `ManagedKafkaEventSource` and `SelfManagedKafkaEventSource`.
	// Default: 100.
	//
	BatchSize *float64 `field:"optional" json:"batchSize" yaml:"batchSize"`
	// If the stream event source mapping should be enabled.
	// Default: true.
	//
	Enabled *bool `field:"optional" json:"enabled" yaml:"enabled"`
	// The maximum amount of time to gather records before invoking the function.
	//
	// Maximum of Duration.minutes(5).
	// See: https://docs.aws.amazon.com/lambda/latest/dg/invocation-eventsourcemapping.html#invocation-eventsourcemapping-batching
	//
	// Default: - Duration.seconds(0) for Kinesis, DynamoDB, and SQS event sources, Duration.millis(500) for MSK, self-managed Kafka, and Amazon MQ.
	//
	MaxBatchingWindow awscdk.Duration `field:"optional" json:"maxBatchingWindow" yaml:"maxBatchingWindow"`
	// Configuration for provisioned pollers that read from the event source.
	//
	// When specified, allows control over the minimum and maximum number of pollers
	// that can be provisioned to process events from the source.
	// See: https://docs.aws.amazon.com/lambda/latest/dg/kafka-scaling-modes.html
	//
	// Default: - no provisioned pollers.
	//
	ProvisionedPollerConfig *ProvisionedPollerConfig `field:"optional" json:"provisionedPollerConfig" yaml:"provisionedPollerConfig"`
	// Where to begin consuming the stream.
	//
	// Required for DynamoDB, Kinesis and Amazon MSK event sources, and for self-managed Kafka
	// event sources unless `consumptionMode` is `KafkaConsumptionMode.QUEUE`. Not supported in
	// queue mode.
	// Default: - no starting position; synthesis fails if the event source requires one.
	//
	StartingPosition awslambda.StartingPosition `field:"optional" json:"startingPosition" yaml:"startingPosition"`
	// The Kafka topic to subscribe to.
	Topic *string `field:"required" json:"topic" yaml:"topic"`
	// * If the function returns an error, split the batch in two and retry.
	// Default: false.
	//
	BisectBatchOnError *bool `field:"optional" json:"bisectBatchOnError" yaml:"bisectBatchOnError"`
	// The identifier for the Kafka consumer group to join.
	//
	// The consumer group ID must be unique among all your Kafka event sources. After creating a Kafka event source mapping with the consumer group ID specified, you cannot update this value.  The value must have a length between 1 and 200 and full the pattern `'[a-zA-Z0-9-\/*:_+=.@-]*'`.
	// When `consumptionMode` is `KafkaConsumptionMode.QUEUE`, this is the name of the share group.
	// See: https://docs.aws.amazon.com/lambda/latest/dg/with-msk.html#services-msk-consumer-group-id
	//
	// Default: - none.
	//
	ConsumerGroupId *string `field:"optional" json:"consumerGroupId" yaml:"consumerGroupId"`
	// Add Customer managed KMS key to encrypt Filter Criteria.
	// See: https://docs.aws.amazon.com/kms/latest/developerguide/concepts.html#aws-managed-cmk
	//
	// Default: - none.
	//
	FilterEncryption awskms.IKey `field:"optional" json:"filterEncryption" yaml:"filterEncryption"`
	// Add filter criteria to Event Source.
	// See: https://docs.aws.amazon.com/lambda/latest/dg/invocation-eventfiltering.html
	//
	// Default: - none.
	//
	Filters *[]*map[string]interface{} `field:"optional" json:"filters" yaml:"filters"`
	// Configuration for logging verbosity from the event source mapping poller.
	// Default: - No logging.
	//
	LogLevel awslambda.EventSourceMappingLogLevel `field:"optional" json:"logLevel" yaml:"logLevel"`
	// The maximum age of a record that Lambda sends to a function for processing.
	//
	// The default value is -1, which sets the maximum age to infinite.
	// When the value is set to infinite, Lambda never discards old records.
	// Record are valid until it expires in the event source.
	// Default: -1.
	//
	MaxRecordAge awscdk.Duration `field:"optional" json:"maxRecordAge" yaml:"maxRecordAge"`
	// Configuration for enhanced monitoring metrics collection.
	// Default: - Enhanced monitoring is disabled.
	//
	MetricsConfig *awslambda.MetricsConfig `field:"optional" json:"metricsConfig" yaml:"metricsConfig"`
	// Add an on Failure Destination for this Kafka event.
	//
	// Supported destinations:
	// - {@link KafkaDlq} - Send failed records to a Kafka topic
	// - SNS topics - Send failed records to an SNS topic
	// - SQS queues - Send failed records to an SQS queue
	// - S3 buckets - Send failed records to an S3 bucket.
	// Default: - discarded records are ignored.
	//
	OnFailure awslambda.IEventSourceDlq `field:"optional" json:"onFailure" yaml:"onFailure"`
	// * Allow functions to return partially successful responses for a batch of records.
	// Default: false.
	//
	ReportBatchItemFailures *bool `field:"optional" json:"reportBatchItemFailures" yaml:"reportBatchItemFailures"`
	// * Maximum number of retry attempts.
	//
	// Set to -1 for infinite retries (until the record expires in the event source).
	// `-1` isn't supported when `consumptionMode` is `KafkaConsumptionMode.QUEUE`.
	// Default: -1 (infinite retries) in stream mode, 0 in queue mode.
	//
	RetryAttempts *float64 `field:"optional" json:"retryAttempts" yaml:"retryAttempts"`
	// Specific configuration settings for a Kafka schema registry.
	// Default: - none.
	//
	SchemaRegistryConfig awslambda.ISchemaRegistry `field:"optional" json:"schemaRegistryConfig" yaml:"schemaRegistryConfig"`
	// The secret with the Kafka credentials, see https://docs.aws.amazon.com/msk/latest/developerguide/msk-password.html for details This field is required if your Kafka brokers are accessed over the Internet.
	// Default: none.
	//
	Secret awssecretsmanager.ISecret `field:"optional" json:"secret" yaml:"secret"`
	// The time from which to start reading, in Unix time seconds.
	// Default: - no timestamp.
	//
	StartingPositionTimestamp *float64 `field:"optional" json:"startingPositionTimestamp" yaml:"startingPositionTimestamp"`
}

