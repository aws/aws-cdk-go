package awsamplifygen3


// The network connectors that the environment's build and runtime compute use.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   networkConfigProperty := &NetworkConfigProperty{
//   	BuildNetworkConnectorArn: jsii.String("buildNetworkConnectorArn"),
//   	ComputeNetworkConnectorArn: jsii.String("computeNetworkConnectorArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-networkconfig.html
//
type CfnAppPropsMixin_NetworkConfigProperty struct {
	// The ARN of the network connector that builds use.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-networkconfig.html#cfn-amplifygen3-app-networkconfig-buildnetworkconnectorarn
	//
	BuildNetworkConnectorArn *string `field:"optional" json:"buildNetworkConnectorArn" yaml:"buildNetworkConnectorArn"`
	// The ARN of the network connector that runtime compute uses.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-networkconfig.html#cfn-amplifygen3-app-networkconfig-computenetworkconnectorarn
	//
	ComputeNetworkConnectorArn *string `field:"optional" json:"computeNetworkConnectorArn" yaml:"computeNetworkConnectorArn"`
}

