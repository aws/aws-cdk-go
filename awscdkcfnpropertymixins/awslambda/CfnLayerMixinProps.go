package awslambda

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnLayerPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnLayerMixinProps := &CfnLayerMixinProps{
//   	Description: jsii.String("description"),
//   	LayerName: jsii.String("layerName"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-lambda-layer.html
//
type CfnLayerMixinProps struct {
	// The description of the layer.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-lambda-layer.html#cfn-lambda-layer-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The name or Amazon Resource Name (ARN) of the layer.
	//
	// If you don't specify a name, CloudFormation generates one. An ARN must be for a layer in the stack's account and Region.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-lambda-layer.html#cfn-lambda-layer-layername
	//
	LayerName *string `field:"optional" json:"layerName" yaml:"layerName"`
	// A list of tags to apply to the layer.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-lambda-layer.html#cfn-lambda-layer-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

