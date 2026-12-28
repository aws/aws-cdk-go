package awsbackupexternal


// Network configuration for the appliance.
//
// Subnet-level settings are fixed at create time; DNS, NTP, and domain settings can be updated.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   networkConfigurationProperty := &NetworkConfigurationProperty{
//   	SubnetGateway: jsii.String("subnetGateway"),
//   	SubnetMask: jsii.String("subnetMask"),
//
//   	// the properties below are optional
//   	DnsServers: &[]*string{
//   		jsii.String("dnsServers"),
//   	},
//   	DomainName: jsii.String("domainName"),
//   	NtpServers: &[]*string{
//   		jsii.String("ntpServers"),
//   	},
//   	SearchDomains: &[]*string{
//   		jsii.String("searchDomains"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-appliance-networkconfiguration.html
//
type CfnAppliance_NetworkConfigurationProperty struct {
	// The gateway of the subnet the appliance nodes are attached to.
	//
	// Set at create time and immutable.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-appliance-networkconfiguration.html#cfn-backupexternal-appliance-networkconfiguration-subnetgateway
	//
	SubnetGateway *string `field:"required" json:"subnetGateway" yaml:"subnetGateway"`
	// The subnet mask of the subnet the appliance nodes are attached to.
	//
	// Set at create time and immutable.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-appliance-networkconfiguration.html#cfn-backupexternal-appliance-networkconfiguration-subnetmask
	//
	SubnetMask *string `field:"required" json:"subnetMask" yaml:"subnetMask"`
	// The DNS servers for the appliance.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-appliance-networkconfiguration.html#cfn-backupexternal-appliance-networkconfiguration-dnsservers
	//
	DnsServers *[]*string `field:"optional" json:"dnsServers" yaml:"dnsServers"`
	// The DNS domain name for the appliance.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-appliance-networkconfiguration.html#cfn-backupexternal-appliance-networkconfiguration-domainname
	//
	DomainName *string `field:"optional" json:"domainName" yaml:"domainName"`
	// The NTP servers for the appliance.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-appliance-networkconfiguration.html#cfn-backupexternal-appliance-networkconfiguration-ntpservers
	//
	NtpServers *[]*string `field:"optional" json:"ntpServers" yaml:"ntpServers"`
	// The DNS search domains for the appliance.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-appliance-networkconfiguration.html#cfn-backupexternal-appliance-networkconfiguration-searchdomains
	//
	SearchDomains *[]*string `field:"optional" json:"searchDomains" yaml:"searchDomains"`
}

