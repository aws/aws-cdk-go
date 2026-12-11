package awselasticloadbalancingproxy

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnProxy`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnProxyProps := &CfnProxyProps{
//   	IpAddressingConfiguration: &IpAddressingConfigurationProperty{
//   		Ipv4Addressability: jsii.String("ipv4Addressability"),
//   		Ipv6Addressability: jsii.String("ipv6Addressability"),
//   	},
//   	Name: jsii.String("name"),
//   	ProxyVersion: jsii.String("proxyVersion"),
//   	RoleArn: jsii.String("roleArn"),
//   	SecurityGroups: &[]*string{
//   		jsii.String("securityGroups"),
//   	},
//   	Subnets: &[]*string{
//   		jsii.String("subnets"),
//   	},
//   	Type: jsii.String("type"),
//
//   	// the properties below are optional
//   	Attributes: &[]interface{}{
//   		&AttributeProperty{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	ConfigurationArchive: &ConfigurationArchiveProperty{
//   		ConfigurationBytes: jsii.String("configurationBytes"),
//   	},
//   	ConfigurationFile: &ConfigurationFileProperty{
//   		ConfigurationBytes: jsii.String("configurationBytes"),
//   	},
//   	CustomerKmsKeyArn: jsii.String("customerKmsKeyArn"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-elasticloadbalancingproxy-proxy.html
//
type CfnProxyProps struct {
	// The IP addressing configuration of the proxy.
	//
	// This configuration cannot be changed after the proxy is created.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-elasticloadbalancingproxy-proxy.html#cfn-elasticloadbalancingproxy-proxy-ipaddressingconfiguration
	//
	IpAddressingConfiguration interface{} `field:"required" json:"ipAddressingConfiguration" yaml:"ipAddressingConfiguration"`
	// The name of the proxy.
	//
	// The name must be unique within your account for the Region.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-elasticloadbalancingproxy-proxy.html#cfn-elasticloadbalancingproxy-proxy-name
	//
	Name *string `field:"required" json:"name" yaml:"name"`
	// The version of the proxy software to run.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-elasticloadbalancingproxy-proxy.html#cfn-elasticloadbalancingproxy-proxy-proxyversion
	//
	ProxyVersion *string `field:"required" json:"proxyVersion" yaml:"proxyVersion"`
	// The Amazon Resource Name (ARN) of the IAM role whose permissions the proxy uses when it calls AWS services.
	//
	// The role's trust policy must allow the ELB for Envoy service to assume the role.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-elasticloadbalancingproxy-proxy.html#cfn-elasticloadbalancingproxy-proxy-rolearn
	//
	RoleArn *string `field:"required" json:"roleArn" yaml:"roleArn"`
	// The IDs of the security groups associated with the proxy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-elasticloadbalancingproxy-proxy.html#cfn-elasticloadbalancingproxy-proxy-securitygroups
	//
	SecurityGroups *[]*string `field:"required" json:"securityGroups" yaml:"securityGroups"`
	// The IDs of the subnets the proxy is deployed into.
	//
	// All subnets must belong to the same VPC and must be in distinct Availability Zones.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-elasticloadbalancingproxy-proxy.html#cfn-elasticloadbalancingproxy-proxy-subnets
	//
	Subnets *[]*string `field:"required" json:"subnets" yaml:"subnets"`
	// The type of the proxy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-elasticloadbalancingproxy-proxy.html#cfn-elasticloadbalancingproxy-proxy-type
	//
	Type *string `field:"required" json:"type" yaml:"type"`
	// The configurable attributes of the proxy, as a list of key-value pairs.
	//
	// Attributes you omit are set to their service-assigned defaults, and removing one from your template resets it to its default. Some attributes can be set only at creation; changing one afterward fails and leaves the proxy unchanged. The AWS WAF setup is one such create-time choice: no web ACL is attached unless you set waf.web_acl_arn at creation to a web ACL you own.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-elasticloadbalancingproxy-proxy.html#cfn-elasticloadbalancingproxy-proxy-attributes
	//
	Attributes interface{} `field:"optional" json:"attributes" yaml:"attributes"`
	// The configuration archive for the proxy.
	//
	// This is a bundle of the files referenced by the configuration file.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-elasticloadbalancingproxy-proxy.html#cfn-elasticloadbalancingproxy-proxy-configurationarchive
	//
	ConfigurationArchive interface{} `field:"optional" json:"configurationArchive" yaml:"configurationArchive"`
	// The configuration file for the proxy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-elasticloadbalancingproxy-proxy.html#cfn-elasticloadbalancingproxy-proxy-configurationfile
	//
	ConfigurationFile interface{} `field:"optional" json:"configurationFile" yaml:"configurationFile"`
	// The ARN of a customer managed AWS KMS key used to encrypt the proxy's configuration.
	//
	// Omit it to use a key owned by the service.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-elasticloadbalancingproxy-proxy.html#cfn-elasticloadbalancingproxy-proxy-customerkmskeyarn
	//
	CustomerKmsKeyArn *string `field:"optional" json:"customerKmsKeyArn" yaml:"customerKmsKeyArn"`
	// The tags assigned to the proxy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-elasticloadbalancingproxy-proxy.html#cfn-elasticloadbalancingproxy-proxy-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

