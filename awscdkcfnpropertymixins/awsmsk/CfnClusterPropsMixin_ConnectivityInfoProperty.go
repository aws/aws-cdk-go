package awsmsk


// Broker access controls.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_msk as msk } from '@aws-cdk/cfn-property-mixins';
//   const connectivityInfoProperty: msk.CfnClusterPropsMixin.ConnectivityInfoProperty = {
//     networkType: 'networkType',
//     publicAccess: {
//       type: 'type',
//     },
//     vpcConnectivity: {
//       clientAuthentication: {
//         sasl: {
//           iam: {
//             enabled: false,
//           },
//           scram: {
//             enabled: false,
//           },
//         },
//         tls: {
//           enabled: false,
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-cluster-connectivityinfo.html
//
type CfnClusterPropsMixin_ConnectivityInfoProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-cluster-connectivityinfo.html#cfn-msk-cluster-connectivityinfo-networktype
	//
	NetworkType *string `field:"optional" json:"networkType" yaml:"networkType"`
	// Access control settings for the cluster's brokers.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-cluster-connectivityinfo.html#cfn-msk-cluster-connectivityinfo-publicaccess
	//
	PublicAccess interface{} `field:"optional" json:"publicAccess" yaml:"publicAccess"`
	// VPC connection control settings for brokers.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-cluster-connectivityinfo.html#cfn-msk-cluster-connectivityinfo-vpcconnectivity
	//
	VpcConnectivity interface{} `field:"optional" json:"vpcConnectivity" yaml:"vpcConnectivity"`
}

