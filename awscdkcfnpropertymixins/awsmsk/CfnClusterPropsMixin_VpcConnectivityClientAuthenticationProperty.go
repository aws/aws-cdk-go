package awsmsk


// Includes all client authentication information for VpcConnectivity.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_msk as msk } from '@aws-cdk/cfn-property-mixins';
//   const vpcConnectivityClientAuthenticationProperty: msk.CfnClusterPropsMixin.VpcConnectivityClientAuthenticationProperty = {
//     sasl: {
//       iam: {
//         enabled: false,
//       },
//       scram: {
//         enabled: false,
//       },
//     },
//     tls: {
//       enabled: false,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-cluster-vpcconnectivityclientauthentication.html
//
type CfnClusterPropsMixin_VpcConnectivityClientAuthenticationProperty struct {
	// Details for VpcConnectivity ClientAuthentication using SASL.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-cluster-vpcconnectivityclientauthentication.html#cfn-msk-cluster-vpcconnectivityclientauthentication-sasl
	//
	Sasl interface{} `field:"optional" json:"sasl" yaml:"sasl"`
	// Details for VpcConnectivity ClientAuthentication using TLS.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-cluster-vpcconnectivityclientauthentication.html#cfn-msk-cluster-vpcconnectivityclientauthentication-tls
	//
	Tls interface{} `field:"optional" json:"tls" yaml:"tls"`
}

