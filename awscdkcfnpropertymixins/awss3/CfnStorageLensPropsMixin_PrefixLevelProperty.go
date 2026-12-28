package awss3


// This resource contains the details of the prefix-level of the Amazon S3 Storage Lens.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3 as s3 } from '@aws-cdk/cfn-property-mixins';
//   const prefixLevelProperty: s3.CfnStorageLensPropsMixin.PrefixLevelProperty = {
//     storageMetrics: {
//       isEnabled: false,
//       selectionCriteria: {
//         delimiter: 'delimiter',
//         maxDepth: 123,
//         minStorageBytesPercentage: 123,
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-prefixlevel.html
//
type CfnStorageLensPropsMixin_PrefixLevelProperty struct {
	// A property for the prefix-level storage metrics for Amazon S3 Storage Lens.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-prefixlevel.html#cfn-s3-storagelens-prefixlevel-storagemetrics
	//
	StorageMetrics interface{} `field:"optional" json:"storageMetrics" yaml:"storageMetrics"`
}

