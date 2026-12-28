package awsrtbfabric


// Describes the configuration of a managed endpoint.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rtbfabric as rtbfabric } from '@aws-cdk/cfn-property-mixins';
//   const managedEndpointConfigurationProperty: rtbfabric.CfnResponderGatewayPropsMixin.ManagedEndpointConfigurationProperty = {
//     autoScalingGroupsConfiguration: {
//       autoScalingGroupNameList: ['autoScalingGroupNameList'],
//       healthCheckConfig: {
//         healthyThresholdCount: 123,
//         intervalSeconds: 123,
//         path: 'path',
//         port: 123,
//         protocol: 'protocol',
//         statusCodeMatcher: 'statusCodeMatcher',
//         timeoutMs: 123,
//         unhealthyThresholdCount: 123,
//       },
//       roleArn: 'roleArn',
//     },
//     eksEndpointsConfiguration: {
//       clusterApiServerCaCertificateChain: 'clusterApiServerCaCertificateChain',
//       clusterApiServerEndpointUri: 'clusterApiServerEndpointUri',
//       clusterName: 'clusterName',
//       endpointsResourceName: 'endpointsResourceName',
//       endpointsResourceNamespace: 'endpointsResourceNamespace',
//       roleArn: 'roleArn',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-respondergateway-managedendpointconfiguration.html
//
type CfnResponderGatewayPropsMixin_ManagedEndpointConfigurationProperty struct {
	// Describes the configuration of an auto scaling group.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-respondergateway-managedendpointconfiguration.html#cfn-rtbfabric-respondergateway-managedendpointconfiguration-autoscalinggroupsconfiguration
	//
	AutoScalingGroupsConfiguration interface{} `field:"optional" json:"autoScalingGroupsConfiguration" yaml:"autoScalingGroupsConfiguration"`
	// Describes the configuration of an Amazon Elastic Kubernetes Service endpoint.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-respondergateway-managedendpointconfiguration.html#cfn-rtbfabric-respondergateway-managedendpointconfiguration-eksendpointsconfiguration
	//
	EksEndpointsConfiguration interface{} `field:"optional" json:"eksEndpointsConfiguration" yaml:"eksEndpointsConfiguration"`
}

