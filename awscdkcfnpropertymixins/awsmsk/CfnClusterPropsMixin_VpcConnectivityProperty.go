package awsmsk


// VPC connection control settings for brokers.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_msk as msk } from '@aws-cdk/cfn-property-mixins';
//   const vpcConnectivityProperty: msk.CfnClusterPropsMixin.VpcConnectivityProperty = {
//     clientAuthentication: {
//       sasl: {
//         iam: {
//           enabled: false,
//         },
//         scram: {
//           enabled: false,
//         },
//       },
//       tls: {
//         enabled: false,
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-cluster-vpcconnectivity.html
//
type CfnClusterPropsMixin_VpcConnectivityProperty struct {
	// VPC connection control settings for brokers.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-cluster-vpcconnectivity.html#cfn-msk-cluster-vpcconnectivity-clientauthentication
	//
	ClientAuthentication interface{} `field:"optional" json:"clientAuthentication" yaml:"clientAuthentication"`
}

