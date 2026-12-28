package previewawscloudfrontmixins

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskms"
)

// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as cloudfront_mixins } from '@aws-cdk/mixins-preview/aws-cloudfront';
//   import { aws_kms as interfaces_kms } from 'aws-cdk-lib/interfaces';
//
//   declare const keyRef: interfaces_kms.IKeyRef;
//   const cfnDistributionAccessLogsS3Props: cloudfront_mixins.CfnDistributionAccessLogsS3Props = {
//     encryptionKey: keyRef,
//     outputFormat: cloudfront_mixins.CfnDistributionAccessLogsOutputFormat.S3.PLAIN,
//     recordFields: [cloudfront_mixins.CfnDistributionAccessLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnDistributionAccessLogsS3Props struct {
	// Encryption key for your delivery bucket.
	//
	// Will attempt to find encryption key if omitted.
	// Experimental.
	EncryptionKey interfacesawskms.IKeyRef `field:"optional" json:"encryptionKey" yaml:"encryptionKey"`
	// Format for log output, options are plain,json,w3c,parquet.
	// Experimental.
	OutputFormat CfnDistributionAccessLogsOutputFormat_S3 `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnDistributionAccessLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

