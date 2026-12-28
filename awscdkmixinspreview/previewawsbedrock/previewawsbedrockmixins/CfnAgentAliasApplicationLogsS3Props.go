package previewawsbedrockmixins

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskms"
)

// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrock_mixins } from '@aws-cdk/mixins-preview/aws-bedrock';
//   import { aws_kms as interfaces_kms } from 'aws-cdk-lib/interfaces';
//
//   declare const keyRef: interfaces_kms.IKeyRef;
//   const cfnAgentAliasApplicationLogsS3Props: bedrock_mixins.CfnAgentAliasApplicationLogsS3Props = {
//     encryptionKey: keyRef,
//     outputFormat: bedrock_mixins.CfnAgentAliasApplicationLogsOutputFormat.S3.PLAIN,
//     recordFields: [bedrock_mixins.CfnAgentAliasApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnAgentAliasApplicationLogsS3Props struct {
	// Encryption key for your delivery bucket.
	//
	// Will attempt to find encryption key if omitted.
	// Experimental.
	EncryptionKey interfacesawskms.IKeyRef `field:"optional" json:"encryptionKey" yaml:"encryptionKey"`
	// Format for log output, options are plain,json,w3c,parquet.
	// Experimental.
	OutputFormat CfnAgentAliasApplicationLogsOutputFormat_S3 `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnAgentAliasApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

