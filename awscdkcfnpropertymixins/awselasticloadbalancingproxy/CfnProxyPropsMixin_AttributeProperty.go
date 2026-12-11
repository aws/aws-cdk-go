package awselasticloadbalancingproxy


// A configurable proxy attribute.
//
// Attributes you do not specify are set to their service-assigned default values.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   attributeProperty := &AttributeProperty{
//   	Key: jsii.String("key"),
//   	Value: jsii.String("value"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-elasticloadbalancingproxy-proxy-attribute.html
//
type CfnProxyPropsMixin_AttributeProperty struct {
	// The name of the attribute.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-elasticloadbalancingproxy-proxy-attribute.html#cfn-elasticloadbalancingproxy-proxy-attribute-key
	//
	Key *string `field:"optional" json:"key" yaml:"key"`
	// The value of the attribute.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-elasticloadbalancingproxy-proxy-attribute.html#cfn-elasticloadbalancingproxy-proxy-attribute-value
	//
	Value *string `field:"optional" json:"value" yaml:"value"`
}

