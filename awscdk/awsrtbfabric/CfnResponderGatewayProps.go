package awsrtbfabric

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnResponderGateway`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnResponderGatewayProps := &CfnResponderGatewayProps{
//   	Port: jsii.Number(123),
//   	Protocol: jsii.String("protocol"),
//   	SecurityGroupIds: &[]interface{}{
//   		jsii.String("securityGroupIds"),
//   	},
//   	SubnetIds: &[]interface{}{
//   		jsii.String("subnetIds"),
//   	},
//   	VpcId: jsii.String("vpcId"),
//
//   	// the properties below are optional
//   	AcmCertificateArn: jsii.String("acmCertificateArn"),
//   	Description: jsii.String("description"),
//   	DomainName: jsii.String("domainName"),
//   	GatewayType: jsii.String("gatewayType"),
//   	ListenerConfig: &ListenerConfigProperty{
//   		Protocols: &[]*string{
//   			jsii.String("protocols"),
//   		},
//   	},
//   	ManagedEndpointConfiguration: &ManagedEndpointConfigurationProperty{
//   		AutoScalingGroupsConfiguration: &AutoScalingGroupsConfigurationProperty{
//   			AutoScalingGroupNameList: &[]*string{
//   				jsii.String("autoScalingGroupNameList"),
//   			},
//   			RoleArn: jsii.String("roleArn"),
//
//   			// the properties below are optional
//   			HealthCheckConfig: &HealthCheckConfigProperty{
//   				Path: jsii.String("path"),
//   				Port: jsii.Number(123),
//
//   				// the properties below are optional
//   				HealthyThresholdCount: jsii.Number(123),
//   				IntervalSeconds: jsii.Number(123),
//   				Protocol: jsii.String("protocol"),
//   				StatusCodeMatcher: jsii.String("statusCodeMatcher"),
//   				TimeoutMs: jsii.Number(123),
//   				UnhealthyThresholdCount: jsii.Number(123),
//   			},
//   		},
//   		EksEndpointsConfiguration: &EksEndpointsConfigurationProperty{
//   			ClusterApiServerCaCertificateChain: jsii.String("clusterApiServerCaCertificateChain"),
//   			ClusterApiServerEndpointUri: jsii.String("clusterApiServerEndpointUri"),
//   			ClusterName: jsii.String("clusterName"),
//   			EndpointsResourceName: jsii.String("endpointsResourceName"),
//   			EndpointsResourceNamespace: jsii.String("endpointsResourceNamespace"),
//   			RoleArn: jsii.String("roleArn"),
//   		},
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	TrustStoreConfiguration: &TrustStoreConfigurationProperty{
//   		CertificateAuthorityCertificates: &[]*string{
//   			jsii.String("certificateAuthorityCertificates"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-respondergateway.html
//
type CfnResponderGatewayProps struct {
	// The networking port to use.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-respondergateway.html#cfn-rtbfabric-respondergateway-port
	//
	Port *float64 `field:"required" json:"port" yaml:"port"`
	// The networking protocol to use.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-respondergateway.html#cfn-rtbfabric-respondergateway-protocol
	//
	Protocol *string `field:"required" json:"protocol" yaml:"protocol"`
	// The unique identifiers of the security groups.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-respondergateway.html#cfn-rtbfabric-respondergateway-securitygroupids
	//
	SecurityGroupIds *[]interface{} `field:"required" json:"securityGroupIds" yaml:"securityGroupIds"`
	// The unique identifiers of the subnets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-respondergateway.html#cfn-rtbfabric-respondergateway-subnetids
	//
	SubnetIds *[]interface{} `field:"required" json:"subnetIds" yaml:"subnetIds"`
	// The unique identifier of the Virtual Private Cloud (VPC).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-respondergateway.html#cfn-rtbfabric-respondergateway-vpcid
	//
	VpcId interface{} `field:"required" json:"vpcId" yaml:"vpcId"`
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
	// A map of the key-value pairs of the tag or tags to assign to the resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-respondergateway.html#cfn-rtbfabric-respondergateway-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The configuration of the trust store.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-respondergateway.html#cfn-rtbfabric-respondergateway-truststoreconfiguration
	//
	TrustStoreConfiguration interface{} `field:"optional" json:"trustStoreConfiguration" yaml:"trustStoreConfiguration"`
}

