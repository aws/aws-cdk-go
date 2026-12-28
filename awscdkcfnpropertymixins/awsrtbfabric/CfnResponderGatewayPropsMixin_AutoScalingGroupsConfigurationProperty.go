package awsrtbfabric


// Describes the configuration of an auto scaling group.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rtbfabric as rtbfabric } from '@aws-cdk/cfn-property-mixins';
//   const autoScalingGroupsConfigurationProperty: rtbfabric.CfnResponderGatewayPropsMixin.AutoScalingGroupsConfigurationProperty = {
//     autoScalingGroupNameList: ['autoScalingGroupNameList'],
//     healthCheckConfig: {
//       healthyThresholdCount: 123,
//       intervalSeconds: 123,
//       path: 'path',
//       port: 123,
//       protocol: 'protocol',
//       statusCodeMatcher: 'statusCodeMatcher',
//       timeoutMs: 123,
//       unhealthyThresholdCount: 123,
//     },
//     roleArn: 'roleArn',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-respondergateway-autoscalinggroupsconfiguration.html
//
type CfnResponderGatewayPropsMixin_AutoScalingGroupsConfigurationProperty struct {
	// The names of the auto scaling group.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-respondergateway-autoscalinggroupsconfiguration.html#cfn-rtbfabric-respondergateway-autoscalinggroupsconfiguration-autoscalinggroupnamelist
	//
	AutoScalingGroupNameList *[]*string `field:"optional" json:"autoScalingGroupNameList" yaml:"autoScalingGroupNameList"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-respondergateway-autoscalinggroupsconfiguration.html#cfn-rtbfabric-respondergateway-autoscalinggroupsconfiguration-healthcheckconfig
	//
	HealthCheckConfig interface{} `field:"optional" json:"healthCheckConfig" yaml:"healthCheckConfig"`
	// The role ARN of the auto scaling group.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-respondergateway-autoscalinggroupsconfiguration.html#cfn-rtbfabric-respondergateway-autoscalinggroupsconfiguration-rolearn
	//
	RoleArn *string `field:"optional" json:"roleArn" yaml:"roleArn"`
}

