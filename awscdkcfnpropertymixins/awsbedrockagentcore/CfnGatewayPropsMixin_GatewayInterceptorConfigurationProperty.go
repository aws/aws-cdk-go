package awsbedrockagentcore


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   gatewayInterceptorConfigurationProperty := &GatewayInterceptorConfigurationProperty{
//   	InputConfiguration: &InterceptorInputConfigurationProperty{
//   		PassRequestHeaders: jsii.Boolean(false),
//   		PayloadFilter: &InterceptorPayloadFilterProperty{
//   			Exclude: &[]interface{}{
//   				&InterceptorPayloadExclusionSelectorProperty{
//   					Field: jsii.String("field"),
//   				},
//   			},
//   		},
//   	},
//   	InterceptionPoints: &[]*string{
//   		jsii.String("interceptionPoints"),
//   	},
//   	Interceptor: &InterceptorConfigurationProperty{
//   		Lambda: &LambdaInterceptorConfigurationProperty{
//   			Arn: jsii.String("arn"),
//   		},
//   	},
//   	ResponseInterceptionMode: jsii.String("responseInterceptionMode"),
//   	ResponseStreamingConfiguration: &ResponseStreamingConfigurationProperty{
//   		MaxEventsPerInvocation: jsii.Number(123),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gateway-gatewayinterceptorconfiguration.html
//
type CfnGatewayPropsMixin_GatewayInterceptorConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gateway-gatewayinterceptorconfiguration.html#cfn-bedrockagentcore-gateway-gatewayinterceptorconfiguration-inputconfiguration
	//
	InputConfiguration interface{} `field:"optional" json:"inputConfiguration" yaml:"inputConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gateway-gatewayinterceptorconfiguration.html#cfn-bedrockagentcore-gateway-gatewayinterceptorconfiguration-interceptionpoints
	//
	InterceptionPoints *[]*string `field:"optional" json:"interceptionPoints" yaml:"interceptionPoints"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gateway-gatewayinterceptorconfiguration.html#cfn-bedrockagentcore-gateway-gatewayinterceptorconfiguration-interceptor
	//
	Interceptor interface{} `field:"optional" json:"interceptor" yaml:"interceptor"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gateway-gatewayinterceptorconfiguration.html#cfn-bedrockagentcore-gateway-gatewayinterceptorconfiguration-responseinterceptionmode
	//
	ResponseInterceptionMode *string `field:"optional" json:"responseInterceptionMode" yaml:"responseInterceptionMode"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gateway-gatewayinterceptorconfiguration.html#cfn-bedrockagentcore-gateway-gatewayinterceptorconfiguration-responsestreamingconfiguration
	//
	ResponseStreamingConfiguration interface{} `field:"optional" json:"responseStreamingConfiguration" yaml:"responseStreamingConfiguration"`
}

