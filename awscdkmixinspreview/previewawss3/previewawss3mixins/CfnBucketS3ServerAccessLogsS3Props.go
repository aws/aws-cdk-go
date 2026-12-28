package previewawss3mixins

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskms"
)

// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as s3_mixins } from '@aws-cdk/mixins-preview/aws-s3';
//   import { aws_kms as interfaces_kms } from 'aws-cdk-lib/interfaces';
//
//   declare const keyRef: interfaces_kms.IKeyRef;
//   const cfnBucketS3ServerAccessLogsS3Props: s3_mixins.CfnBucketS3ServerAccessLogsS3Props = {
//     encryptionKey: keyRef,
//     outputFormat: s3_mixins.CfnBucketS3ServerAccessLogsOutputFormat.S3.JSON,
//     recordFields: [s3_mixins.CfnBucketS3ServerAccessLogsRecordFields.SCHEMA_VERSION_ID],
//   };
//
// Experimental.
type CfnBucketS3ServerAccessLogsS3Props struct {
	// Encryption key for your delivery bucket.
	//
	// Will attempt to find encryption key if omitted.
	// Experimental.
	EncryptionKey interfacesawskms.IKeyRef `field:"optional" json:"encryptionKey" yaml:"encryptionKey"`
	// Format for log output, options are json,parquet.
	// Experimental.
	OutputFormat CfnBucketS3ServerAccessLogsOutputFormat_S3 `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnBucketS3ServerAccessLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

