package awsec2

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnVPCEncryptionControlPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnVPCEncryptionControlMixinProps := &CfnVPCEncryptionControlMixinProps{
//   	ApiGatewayV2ExclusionInput: jsii.String("apiGatewayV2ExclusionInput"),
//   	EgressOnlyInternetGatewayExclusionInput: jsii.String("egressOnlyInternetGatewayExclusionInput"),
//   	ElasticFileSystemExclusionInput: jsii.String("elasticFileSystemExclusionInput"),
//   	GlobalAcceleratorExclusionInput: jsii.String("globalAcceleratorExclusionInput"),
//   	InternetGatewayExclusionInput: jsii.String("internetGatewayExclusionInput"),
//   	LambdaExclusionInput: jsii.String("lambdaExclusionInput"),
//   	Mode: jsii.String("mode"),
//   	NatGatewayExclusionInput: jsii.String("natGatewayExclusionInput"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	VirtualPrivateGatewayExclusionInput: jsii.String("virtualPrivateGatewayExclusionInput"),
//   	VpcId: jsii.String("vpcId"),
//   	VpcLatticeExclusionInput: jsii.String("vpcLatticeExclusionInput"),
//   	VpcPeeringExclusionInput: jsii.String("vpcPeeringExclusionInput"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ec2-vpcencryptioncontrol.html
//
type CfnVPCEncryptionControlMixinProps struct {
	// Used to enable or disable API Gateway V2 exclusion.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ec2-vpcencryptioncontrol.html#cfn-ec2-vpcencryptioncontrol-apigatewayv2exclusioninput
	//
	ApiGatewayV2ExclusionInput *string `field:"optional" json:"apiGatewayV2ExclusionInput" yaml:"apiGatewayV2ExclusionInput"`
	// Specifies whether to exclude egress-only internet gateway traffic from encryption enforcement.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ec2-vpcencryptioncontrol.html#cfn-ec2-vpcencryptioncontrol-egressonlyinternetgatewayexclusioninput
	//
	EgressOnlyInternetGatewayExclusionInput *string `field:"optional" json:"egressOnlyInternetGatewayExclusionInput" yaml:"egressOnlyInternetGatewayExclusionInput"`
	// Specifies whether to exclude Elastic File System traffic from encryption enforcement.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ec2-vpcencryptioncontrol.html#cfn-ec2-vpcencryptioncontrol-elasticfilesystemexclusioninput
	//
	ElasticFileSystemExclusionInput *string `field:"optional" json:"elasticFileSystemExclusionInput" yaml:"elasticFileSystemExclusionInput"`
	// Used to enable or disable Global Accelerator exclusion.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ec2-vpcencryptioncontrol.html#cfn-ec2-vpcencryptioncontrol-globalacceleratorexclusioninput
	//
	GlobalAcceleratorExclusionInput *string `field:"optional" json:"globalAcceleratorExclusionInput" yaml:"globalAcceleratorExclusionInput"`
	// Specifies whether to exclude internet gateway traffic from encryption enforcement.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ec2-vpcencryptioncontrol.html#cfn-ec2-vpcencryptioncontrol-internetgatewayexclusioninput
	//
	InternetGatewayExclusionInput *string `field:"optional" json:"internetGatewayExclusionInput" yaml:"internetGatewayExclusionInput"`
	// Specifies whether to exclude Lambda function traffic from encryption enforcement.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ec2-vpcencryptioncontrol.html#cfn-ec2-vpcencryptioncontrol-lambdaexclusioninput
	//
	LambdaExclusionInput *string `field:"optional" json:"lambdaExclusionInput" yaml:"lambdaExclusionInput"`
	// The encryption mode for the VPC Encryption Control configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ec2-vpcencryptioncontrol.html#cfn-ec2-vpcencryptioncontrol-mode
	//
	Mode *string `field:"optional" json:"mode" yaml:"mode"`
	// Specifies whether to exclude NAT gateway traffic from encryption enforcement.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ec2-vpcencryptioncontrol.html#cfn-ec2-vpcencryptioncontrol-natgatewayexclusioninput
	//
	NatGatewayExclusionInput *string `field:"optional" json:"natGatewayExclusionInput" yaml:"natGatewayExclusionInput"`
	// The tags assigned to the VPC Encryption Control configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ec2-vpcencryptioncontrol.html#cfn-ec2-vpcencryptioncontrol-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// Specifies whether to exclude virtual private gateway traffic from encryption enforcement.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ec2-vpcencryptioncontrol.html#cfn-ec2-vpcencryptioncontrol-virtualprivategatewayexclusioninput
	//
	VirtualPrivateGatewayExclusionInput *string `field:"optional" json:"virtualPrivateGatewayExclusionInput" yaml:"virtualPrivateGatewayExclusionInput"`
	// The ID of the VPC for which to create the encryption control configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ec2-vpcencryptioncontrol.html#cfn-ec2-vpcencryptioncontrol-vpcid
	//
	VpcId *string `field:"optional" json:"vpcId" yaml:"vpcId"`
	// Specifies whether to exclude VPC Lattice traffic from encryption enforcement.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ec2-vpcencryptioncontrol.html#cfn-ec2-vpcencryptioncontrol-vpclatticeexclusioninput
	//
	VpcLatticeExclusionInput *string `field:"optional" json:"vpcLatticeExclusionInput" yaml:"vpcLatticeExclusionInput"`
	// Specifies whether to exclude VPC peering connection traffic from encryption enforcement.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ec2-vpcencryptioncontrol.html#cfn-ec2-vpcencryptioncontrol-vpcpeeringexclusioninput
	//
	VpcPeeringExclusionInput *string `field:"optional" json:"vpcPeeringExclusionInput" yaml:"vpcPeeringExclusionInput"`
}

