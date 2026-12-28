package previewawselementalinferencemixins

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskms"
)

// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as elementalinference_mixins } from '@aws-cdk/mixins-preview/aws-elementalinference';
//   import { aws_kms as interfaces_kms } from 'aws-cdk-lib/interfaces';
//
//   declare const keyRef: interfaces_kms.IKeyRef;
//   const cfnFeedApplicationLogsS3Props: elementalinference_mixins.CfnFeedApplicationLogsS3Props = {
//     encryptionKey: keyRef,
//     outputFormat: elementalinference_mixins.CfnFeedApplicationLogsOutputFormat.S3.PLAIN,
//     recordFields: [elementalinference_mixins.CfnFeedApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnFeedApplicationLogsS3Props struct {
	// Encryption key for your delivery bucket.
	//
	// Will attempt to find encryption key if omitted.
	// Experimental.
	EncryptionKey interfacesawskms.IKeyRef `field:"optional" json:"encryptionKey" yaml:"encryptionKey"`
	// Format for log output, options are plain,json,w3c,parquet.
	// Experimental.
	OutputFormat CfnFeedApplicationLogsOutputFormat_S3 `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnFeedApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

