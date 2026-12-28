package awsevents


// Whether EventBridge include detailed event information in the records it generates.
//
// Detailed data can be useful for troubleshooting and debugging.
//  This information includes details of the event itself, as well as target details.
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
type IncludeDetail string

const (
	// FULL: Include all details related to event itself and the request EventBridge sends to the target.
	//
	// Detailed data can be useful for troubleshooting and debugging.
	IncludeDetail_FULL IncludeDetail = "FULL"
	// NONE: Does not include any details.
	IncludeDetail_NONE IncludeDetail = "NONE"
)

