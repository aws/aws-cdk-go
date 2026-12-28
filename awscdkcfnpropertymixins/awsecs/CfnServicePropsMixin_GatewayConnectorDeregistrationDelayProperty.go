package awsecs


// The amount of time to allow in-flight requests to complete before a deregistering target is removed.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   gatewayConnectorDeregistrationDelayProperty := &GatewayConnectorDeregistrationDelayProperty{
//   	TimeoutSeconds: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-service-gatewayconnectorderegistrationdelay.html
//
type CfnServicePropsMixin_GatewayConnectorDeregistrationDelayProperty struct {
	// The amount of time, in seconds, to wait before a deregistering target is removed.
	//
	// A value of ``0`` removes the target immediately. The valid range is 0-3600 seconds. The default value is 300 seconds.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-service-gatewayconnectorderegistrationdelay.html#cfn-ecs-service-gatewayconnectorderegistrationdelay-timeoutseconds
	//
	TimeoutSeconds *float64 `field:"optional" json:"timeoutSeconds" yaml:"timeoutSeconds"`
}

