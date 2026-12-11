package awsbedrockagentcore


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   responseStreamingConfigurationProperty := &ResponseStreamingConfigurationProperty{
//   	MaxEventsPerInvocation: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gateway-responsestreamingconfiguration.html
//
type CfnGatewayPropsMixin_ResponseStreamingConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gateway-responsestreamingconfiguration.html#cfn-bedrockagentcore-gateway-responsestreamingconfiguration-maxeventsperinvocation
	//
	MaxEventsPerInvocation *float64 `field:"optional" json:"maxEventsPerInvocation" yaml:"maxEventsPerInvocation"`
}

