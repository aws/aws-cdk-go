package awssagemaker


// The cluster-level configuration for restricted instance groups, including shared environment settings for inter-RIG communication and FSx Lustre sharing.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const restrictedInstanceGroupsConfigProperty: sagemaker.CfnClusterPropsMixin.RestrictedInstanceGroupsConfigProperty = {
//     sharedEnvironmentConfig: {
//       fSxLustreConfig: {
//         perUnitStorageThroughput: 123,
//         sizeInGiB: 123,
//       },
//       fSxLustreDeletionPolicy: 'fSxLustreDeletionPolicy',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-restrictedinstancegroupsconfig.html
//
type CfnClusterPropsMixin_RestrictedInstanceGroupsConfigProperty struct {
	// The shared environment configuration for restricted instance groups that use cluster-level shared FSx Lustre storage.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-restrictedinstancegroupsconfig.html#cfn-sagemaker-cluster-restrictedinstancegroupsconfig-sharedenvironmentconfig
	//
	SharedEnvironmentConfig interface{} `field:"optional" json:"sharedEnvironmentConfig" yaml:"sharedEnvironmentConfig"`
}

