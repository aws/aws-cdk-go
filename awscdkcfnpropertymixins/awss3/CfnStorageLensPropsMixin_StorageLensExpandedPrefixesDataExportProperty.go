package awss3


// This resource specifies the properties of your S3 Storage Lens Expanded Prefixes metrics export.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3 as s3 } from '@aws-cdk/cfn-property-mixins';
//
//   declare const sses3: any;
//   const storageLensExpandedPrefixesDataExportProperty: s3.CfnStorageLensPropsMixin.StorageLensExpandedPrefixesDataExportProperty = {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-storagelensexpandedprefixesdataexport.html
//
type CfnStorageLensPropsMixin_StorageLensExpandedPrefixesDataExportProperty struct {
	// This property specifies the general purpose bucket where the S3 Storage Lens Expanded Prefixes metrics export files are located.
	//
	// At least one export destination must be specified.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-storagelensexpandedprefixesdataexport.html#cfn-s3-storagelens-storagelensexpandedprefixesdataexport-s3bucketdestination
	//
	S3BucketDestination interface{} `field:"optional" json:"s3BucketDestination" yaml:"s3BucketDestination"`
	// This property configures S3 Storage Lens Expanded Prefixes metrics report to read-only S3 table buckets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-storagelensexpandedprefixesdataexport.html#cfn-s3-storagelens-storagelensexpandedprefixesdataexport-storagelenstabledestination
	//
	StorageLensTableDestination interface{} `field:"optional" json:"storageLensTableDestination" yaml:"storageLensTableDestination"`
}

