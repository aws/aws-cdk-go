package awsrtbfabric

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnResponderGatewayPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rtbfabric as rtbfabric } from '@aws-cdk/cfn-property-mixins';
//   const cfnResponderGatewayMixinProps: rtbfabric.CfnResponderGatewayMixinProps = {
//     acmCertificateArn: 'acmCertificateArn',
//     description: 'description',
//     domainName: 'domainName',
//     gatewayType: 'gatewayType',
//     listenerConfig: {
//       protocols: ['protocols'],
//     },
//     managedEndpointConfiguration: {
//       autoScalingGroupsConfiguration: {
//         autoScalingGroupNameList: ['autoScalingGroupNameList'],
//         healthCheckConfig: {
//           healthyThresholdCount: 123,
//           intervalSeconds: 123,
//           path: 'path',
//           port: 123,
//           protocol: 'protocol',
//           statusCodeMatcher: 'statusCodeMatcher',
//           timeoutMs: 123,
//           unhealthyThresholdCount: 123,
//         },
//         roleArn: 'roleArn',
//       },
//       eksEndpointsConfiguration: {
//         clusterApiServerCaCertificateChain: 'clusterApiServerCaCertificateChain',
//         clusterApiServerEndpointUri: 'clusterApiServerEndpointUri',
//         clusterName: 'clusterName',
//         endpointsResourceName: 'endpointsResourceName',
//         endpointsResourceNamespace: 'endpointsResourceNamespace',
//         roleArn: 'roleArn',
//       },
//     },
//     port: 123,
//     protocol: 'protocol',
//     securityGroupIds: ['securityGroupIds'],
//     subnetIds: ['subnetIds'],
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     trustStoreConfiguration: {
//       certificateAuthorityCertificates: ['certificateAuthorityCertificates'],
//     },
//     vpcId: 'vpcId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-respondergateway.html
//
type CfnResponderGatewayMixinProps struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-respondergateway.html#cfn-rtbfabric-respondergateway-acmcertificatearn
	//
	AcmCertificateArn interface{} `field:"optional" json:"acmCertificateArn" yaml:"acmCertificateArn"`
	// An optional description for the responder gateway.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-respondergateway.html#cfn-rtbfabric-respondergateway-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The domain name for the responder gateway.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-respondergateway.html#cfn-rtbfabric-respondergateway-domainname
	//
	DomainName *string `field:"optional" json:"domainName" yaml:"domainName"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-respondergateway.html#cfn-rtbfabric-respondergateway-gatewaytype
	//
	GatewayType *string `field:"optional" json:"gatewayType" yaml:"gatewayType"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-respondergateway.html#cfn-rtbfabric-respondergateway-listenerconfig
	//
	ListenerConfig interface{} `field:"optional" json:"listenerConfig" yaml:"listenerConfig"`
	// The configuration for the managed endpoint.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-respondergateway.html#cfn-rtbfabric-respondergateway-managedendpointconfiguration
	//
	ManagedEndpointConfiguration interface{} `field:"optional" json:"managedEndpointConfiguration" yaml:"managedEndpointConfiguration"`
	// The networking port to use.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-respondergateway.html#cfn-rtbfabric-respondergateway-port
	//
	Port *float64 `field:"optional" json:"port" yaml:"port"`
	// The networking protocol to use.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-respondergateway.html#cfn-rtbfabric-respondergateway-protocol
	//
	Protocol *string `field:"optional" json:"protocol" yaml:"protocol"`
	// The unique identifiers of the security groups.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-respondergateway.html#cfn-rtbfabric-respondergateway-securitygroupids
	//
	SecurityGroupIds *[]interface{} `field:"optional" json:"securityGroupIds" yaml:"securityGroupIds"`
	// The unique identifiers of the subnets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-respondergateway.html#cfn-rtbfabric-respondergateway-subnetids
	//
	SubnetIds *[]interface{} `field:"optional" json:"subnetIds" yaml:"subnetIds"`
	// A map of the key-value pairs of the tag or tags to assign to the resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-respondergateway.html#cfn-rtbfabric-respondergateway-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The configuration of the trust store.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-respondergateway.html#cfn-rtbfabric-respondergateway-truststoreconfiguration
	//
	TrustStoreConfiguration interface{} `field:"optional" json:"trustStoreConfiguration" yaml:"trustStoreConfiguration"`
	// The unique identifier of the Virtual Private Cloud (VPC).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-respondergateway.html#cfn-rtbfabric-respondergateway-vpcid
	//
	VpcId interface{} `field:"optional" json:"vpcId" yaml:"vpcId"`
}

