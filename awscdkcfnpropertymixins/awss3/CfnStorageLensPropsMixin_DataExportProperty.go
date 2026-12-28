package awss3


// This resource contains the details of the Amazon S3 Storage Lens metrics export.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3 as s3 } from '@aws-cdk/cfn-property-mixins';
//
//   declare const sses3: any;
//   const dataExportProperty: s3.CfnStorageLensPropsMixin.DataExportProperty = {
//     cloudWatchMetrics: {
//       isEnabled: false,
//     },
//     s3BucketDestination: {
//       accountId: 'accountId',
//       arn: 'arn',
//       encryption: {
//         ssekms: {
//           keyId: 'keyId',
//         },
//         sses3: sses3,
//       },
//       format: 'format',
//       outputSchemaVersion: 'outputSchemaVersion',
//       prefix: 'prefix',
//     },
//     storageLensTableDestination: {
//       encryption: {
//         ssekms: {
//           keyId: 'keyId',
//         },
//         sses3: sses3,
//       },
//       isEnabled: false,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-dataexport.html
//
type CfnStorageLensPropsMixin_DataExportProperty struct {
	// This property enables the Amazon CloudWatch publishing option for S3 Storage Lens metrics.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-dataexport.html#cfn-s3-storagelens-dataexport-cloudwatchmetrics
	//
	CloudWatchMetrics interface{} `field:"optional" json:"cloudWatchMetrics" yaml:"cloudWatchMetrics"`
	// This property contains the details of the bucket where the S3 Storage Lens metrics export will be placed.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-dataexport.html#cfn-s3-storagelens-dataexport-s3bucketdestination
	//
	S3BucketDestination interface{} `field:"optional" json:"s3BucketDestination" yaml:"s3BucketDestination"`
	// This property contains the details of the S3 table bucket where the S3 Storage Lens default metrics report will be placed.
	//
	// This property enables you to store your Storage Lens metrics in read-only S3 Tables.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-dataexport.html#cfn-s3-storagelens-dataexport-storagelenstabledestination
	//
	StorageLensTableDestination interface{} `field:"optional" json:"storageLensTableDestination" yaml:"storageLensTableDestination"`
}

