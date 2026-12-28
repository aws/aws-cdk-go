package previewawsqbusinessmixins

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskms"
)

// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as qbusiness_mixins } from '@aws-cdk/mixins-preview/aws-qbusiness';
//   import { aws_kms as interfaces_kms } from 'aws-cdk-lib/interfaces';
//
//   declare const keyRef: interfaces_kms.IKeyRef;
//   const cfnApplicationSyncJobLogsS3Props: qbusiness_mixins.CfnApplicationSyncJobLogsS3Props = {
//     encryptionKey: keyRef,
//     outputFormat: qbusiness_mixins.CfnApplicationSyncJobLogsOutputFormat.S3.PLAIN,
//     recordFields: [qbusiness_mixins.CfnApplicationSyncJobLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnApplicationSyncJobLogsS3Props struct {
	// Encryption key for your delivery bucket.
	//
	// Will attempt to find encryption key if omitted.
	// Experimental.
	EncryptionKey interfacesawskms.IKeyRef `field:"optional" json:"encryptionKey" yaml:"encryptionKey"`
	// Format for log output, options are plain,json,w3c,parquet.
	// Experimental.
	OutputFormat CfnApplicationSyncJobLogsOutputFormat_S3 `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnApplicationSyncJobLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

