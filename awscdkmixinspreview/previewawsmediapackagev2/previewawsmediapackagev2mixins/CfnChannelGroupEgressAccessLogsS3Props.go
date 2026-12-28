package previewawsmediapackagev2mixins

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskms"
)

// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as mediapackagev2_mixins } from '@aws-cdk/mixins-preview/aws-mediapackagev2';
//   import { aws_kms as interfaces_kms } from 'aws-cdk-lib/interfaces';
//
//   declare const keyRef: interfaces_kms.IKeyRef;
//   const cfnChannelGroupEgressAccessLogsS3Props: mediapackagev2_mixins.CfnChannelGroupEgressAccessLogsS3Props = {
//     encryptionKey: keyRef,
//     outputFormat: mediapackagev2_mixins.CfnChannelGroupEgressAccessLogsOutputFormat.S3.PLAIN,
//     recordFields: [mediapackagev2_mixins.CfnChannelGroupEgressAccessLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnChannelGroupEgressAccessLogsS3Props struct {
	// Encryption key for your delivery bucket.
	//
	// Will attempt to find encryption key if omitted.
	// Experimental.
	EncryptionKey interfacesawskms.IKeyRef `field:"optional" json:"encryptionKey" yaml:"encryptionKey"`
	// Format for log output, options are plain,json,w3c,parquet.
	// Experimental.
	OutputFormat CfnChannelGroupEgressAccessLogsOutputFormat_S3 `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnChannelGroupEgressAccessLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

