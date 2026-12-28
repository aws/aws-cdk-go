package awsevents


// The level of logging detail to include.
//
// This applies to all log destinations for the event bus.
//
// Example:
//   import "github.com/aws/aws-cdk-go/awscdkmixinspreview"
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//
//   eventBus := events.NewEventBus(scope, jsii.String("EventBus"), &EventBusProps{
//   	EventBusName: jsii.String("my-event-bus"),
//   	LogConfig: &LogConfig{
//   		IncludeDetail: events.IncludeDetail_NONE,
//   		Level: events.Level_ERROR,
//   	},
//   })
//
//   logsBucket := s3.NewBucket(scope, jsii.String("Bucket"))
//
//   eventBus.With(eventBusMixins.CfnEventBusLogsMixin_INFO_LOGS().ToS3(logsBucket))
//
//   // can also set up log delivery ot encrypted buckets
//   key := kms.NewKey(scope, jsii.String("EncryptionKey"), &KeyProps{
//   	Enabled: jsii.Boolean(true),
//   })
//
//   encryptedBucket := s3.NewBucket(scope, jsii.String("EncryptedBucket"), &BucketProps{
//   	EncryptionKey: key,
//   })
//
//   // if no key is provided, the Mixin will attempt to find it using EncryptedResources.of()
//   eventBus.With(eventBusMixins.CfnEventBusLogsMixin_ERROR_LOGS().ToS3(encryptedBucket, &CfnEventBusErrorLogsS3Props{
//   	EncryptionKey: key,
//   }))
//
type Level string

const (
	// INFO: EventBridge sends any logs related to errors, as well as major steps performed during event processing.
	Level_INFO Level = "INFO"
	// ERROR: EventBridge sends any logs related to errors generated during event processing and target delivery.
	Level_ERROR Level = "ERROR"
	// TRACE: EventBridge sends any logs generated during all steps in the event processing.
	Level_TRACE Level = "TRACE"
	// OFF: EventBridge does not send any logs.
	//
	// This is the default.
	Level_OFF Level = "OFF"
)

