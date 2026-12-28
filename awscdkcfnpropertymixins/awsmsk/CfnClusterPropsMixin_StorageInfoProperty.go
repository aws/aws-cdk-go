package awsmsk


// Contains information about storage volumes attached to Amazon MSK broker nodes.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_msk as msk } from '@aws-cdk/cfn-property-mixins';
//   const storageInfoProperty: msk.CfnClusterPropsMixin.StorageInfoProperty = {
//     ebsStorageInfo: {
//       provisionedThroughput: {
//         enabled: false,
//         volumeThroughput: 123,
//       },
//       volumeSize: 123,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-cluster-storageinfo.html
//
type CfnClusterPropsMixin_StorageInfoProperty struct {
	// EBS volume information.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-cluster-storageinfo.html#cfn-msk-cluster-storageinfo-ebsstorageinfo
	//
	EbsStorageInfo interface{} `field:"optional" json:"ebsStorageInfo" yaml:"ebsStorageInfo"`
}

