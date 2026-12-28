package awsbackupexternal

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnAppliance`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnApplianceProps := &CfnApplianceProps{
//   	ApplianceIamRoleArn: jsii.String("applianceIamRoleArn"),
//   	ApplianceName: jsii.String("applianceName"),
//   	EnvironmentType: jsii.String("environmentType"),
//   	NetworkConfiguration: &NetworkConfigurationProperty{
//   		SubnetGateway: jsii.String("subnetGateway"),
//   		SubnetMask: jsii.String("subnetMask"),
//
//   		// the properties below are optional
//   		DnsServers: &[]*string{
//   			jsii.String("dnsServers"),
//   		},
//   		DomainName: jsii.String("domainName"),
//   		NtpServers: &[]*string{
//   			jsii.String("ntpServers"),
//   		},
//   		SearchDomains: &[]*string{
//   			jsii.String("searchDomains"),
//   		},
//   	},
//   	NodeFaultTolerance: jsii.Number(123),
//
//   	// the properties below are optional
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-appliance.html
//
type CfnApplianceProps struct {
	// The ARN of the IAM role the appliance assumes.
	//
	// Unlike NetworkConfiguration, a role change is applied synchronously and needs no stabilization.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-appliance.html#cfn-backupexternal-appliance-applianceiamrolearn
	//
	ApplianceIamRoleArn *string `field:"required" json:"applianceIamRoleArn" yaml:"applianceIamRoleArn"`
	// The name of the appliance.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-appliance.html#cfn-backupexternal-appliance-appliancename
	//
	ApplianceName *string `field:"required" json:"applianceName" yaml:"applianceName"`
	// The environment the appliance runs in.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-appliance.html#cfn-backupexternal-appliance-environmenttype
	//
	EnvironmentType *string `field:"required" json:"environmentType" yaml:"environmentType"`
	// Network configuration for the appliance.
	//
	// Subnet-level settings are fixed at create time; DNS, NTP, and domain settings can be updated.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-appliance.html#cfn-backupexternal-appliance-networkconfiguration
	//
	NetworkConfiguration interface{} `field:"required" json:"networkConfiguration" yaml:"networkConfiguration"`
	// The number of node failures the appliance can tolerate.
	//
	// Changing this value requires replacement, because the matching EC2 node instances are provisioned by separate stack resources.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-appliance.html#cfn-backupexternal-appliance-nodefaulttolerance
	//
	NodeFaultTolerance *float64 `field:"required" json:"nodeFaultTolerance" yaml:"nodeFaultTolerance"`
	// The tags to associate with the appliance.
	//
	// Applied at create time and reconciled on update.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-appliance.html#cfn-backupexternal-appliance-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

