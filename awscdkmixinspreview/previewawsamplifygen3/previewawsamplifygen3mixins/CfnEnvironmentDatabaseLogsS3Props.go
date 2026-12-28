package previewawsamplifygen3mixins

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskms"
)

// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as amplifygen3_mixins } from '@aws-cdk/mixins-preview/aws-amplifygen3';
//   import { aws_kms as interfaces_kms } from 'aws-cdk-lib/interfaces';
//
//   declare const keyRef: interfaces_kms.IKeyRef;
//   const cfnEnvironmentDatabaseLogsS3Props: amplifygen3_mixins.CfnEnvironmentDatabaseLogsS3Props = {
//     encryptionKey: keyRef,
//     outputFormat: amplifygen3_mixins.CfnEnvironmentDatabaseLogsOutputFormat.S3.PLAIN,
//     recordFields: [amplifygen3_mixins.CfnEnvironmentDatabaseLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnEnvironmentDatabaseLogsS3Props struct {
	// Encryption key for your delivery bucket.
	//
	// Will attempt to find encryption key if omitted.
	// Experimental.
	EncryptionKey interfacesawskms.IKeyRef `field:"optional" json:"encryptionKey" yaml:"encryptionKey"`
	// Format for log output, options are plain,json,w3c,parquet.
	// Experimental.
	OutputFormat CfnEnvironmentDatabaseLogsOutputFormat_S3 `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnEnvironmentDatabaseLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

