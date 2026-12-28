package awss3


// Specifies data related to access patterns to be collected and made available to analyze the tradeoffs between different storage classes for an Amazon S3 bucket.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3 as s3 } from '@aws-cdk/cfn-property-mixins';
//   const storageClassAnalysisProperty: s3.CfnBucketPropsMixin.StorageClassAnalysisProperty = {
//     dataExport: {
//       destination: {
//         bucketAccountId: 'bucketAccountId',
//         bucketArn: 'bucketArn',
//         format: 'format',
//         prefix: 'prefix',
//       },
//       outputSchemaVersion: 'outputSchemaVersion',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-storageclassanalysis.html
//
type CfnBucketPropsMixin_StorageClassAnalysisProperty struct {
	// Specifies how data related to the storage class analysis for an Amazon S3 bucket should be exported.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-storageclassanalysis.html#cfn-s3-bucket-storageclassanalysis-dataexport
	//
	DataExport interface{} `field:"optional" json:"dataExport" yaml:"dataExport"`
}

