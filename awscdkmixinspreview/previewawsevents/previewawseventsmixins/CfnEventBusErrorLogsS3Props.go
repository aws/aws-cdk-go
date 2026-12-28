package previewawseventsmixins

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskms"
)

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
// Experimental.
type CfnEventBusErrorLogsS3Props struct {
	// Encryption key for your delivery bucket.
	//
	// Will attempt to find encryption key if omitted.
	// Experimental.
	EncryptionKey interfacesawskms.IKeyRef `field:"optional" json:"encryptionKey" yaml:"encryptionKey"`
	// Format for log output, options are plain,json,w3c,parquet.
	// Experimental.
	OutputFormat CfnEventBusErrorLogsOutputFormat_S3 `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnEventBusErrorLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

