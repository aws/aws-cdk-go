package awsecs


// A gateway connector that attaches an Amazon ECS service to a gateway ingress path.
//
// The connector specifies the service port that receives gateway-managed ingress traffic, along with the health check and traffic filters that the gateway applies. A service can have at most one gateway connector.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   gatewayConnectorProperty := &GatewayConnectorProperty{
//   	PortName: jsii.String("portName"),
//
//   	// the properties below are optional
//   	DeregistrationDelay: &GatewayConnectorDeregistrationDelayProperty{
//   		TimeoutSeconds: jsii.Number(123),
//   	},
//   	Filters: &GatewayConnectorFiltersProperty{
//   		AccessTypes: &[]*string{
//   			jsii.String("accessTypes"),
//   		},
//   	},
//   	HealthCheck: &GatewayConnectorHealthCheckProperty{
//   		HealthCheckIntervalSeconds: jsii.Number(123),
//   		HealthCheckPath: jsii.String("healthCheckPath"),
//   		HealthCheckPort: jsii.Number(123),
//   		HealthCheckProtocol: jsii.String("healthCheckProtocol"),
//   		HealthCheckTimeoutSeconds: jsii.Number(123),
//   		HealthyThresholdCount: jsii.Number(123),
//   		Matcher: &GatewayConnectorHealthCheckMatcherProperty{
//   			GrpcCode: jsii.String("grpcCode"),
//   			HttpCode: jsii.String("httpCode"),
//   		},
//   		UnhealthyThresholdCount: jsii.Number(123),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-service-gatewayconnector.html
//
type CfnService_GatewayConnectorProperty struct {
	// The name of the service port that the gateway routes ingress traffic to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-service-gatewayconnector.html#cfn-ecs-service-gatewayconnector-portname
	//
	PortName *string `field:"required" json:"portName" yaml:"portName"`
	// The amount of time to allow in-flight requests to complete before a deregistering target is removed.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-service-gatewayconnector.html#cfn-ecs-service-gatewayconnector-deregistrationdelay
	//
	DeregistrationDelay interface{} `field:"optional" json:"deregistrationDelay" yaml:"deregistrationDelay"`
	// The filters that determine which gateway ingress paths a connector applies to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-service-gatewayconnector.html#cfn-ecs-service-gatewayconnector-filters
	//
	Filters interface{} `field:"optional" json:"filters" yaml:"filters"`
	// The health check configuration that a gateway uses to evaluate the targets associated with a gateway connector.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-service-gatewayconnector.html#cfn-ecs-service-gatewayconnector-healthcheck
	//
	HealthCheck interface{} `field:"optional" json:"healthCheck" yaml:"healthCheck"`
}

