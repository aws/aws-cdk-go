package awsbackupexternal


// Provider configuration for a Microsoft SQL Server resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   mssqlServerConfigurationProperty := &MssqlServerConfigurationProperty{
//   	Endpoint: jsii.String("endpoint"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-mssqlserverconfiguration.html
//
type CfnResourceProviderPropsMixin_MssqlServerConfigurationProperty struct {
	// The network endpoint (IP address, hostname, or FQDN) used to connect to the SQL Server.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-mssqlserverconfiguration.html#cfn-backupexternal-resourceprovider-mssqlserverconfiguration-endpoint
	//
	Endpoint *string `field:"optional" json:"endpoint" yaml:"endpoint"`
}

