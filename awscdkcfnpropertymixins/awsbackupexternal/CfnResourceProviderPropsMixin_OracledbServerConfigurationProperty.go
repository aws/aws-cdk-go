package awsbackupexternal


// Provider configuration for a standalone Oracle Database server resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   oracledbServerConfigurationProperty := &OracledbServerConfigurationProperty{
//   	Endpoint: jsii.String("endpoint"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-oracledbserverconfiguration.html
//
type CfnResourceProviderPropsMixin_OracledbServerConfigurationProperty struct {
	// The network endpoint (IP address, hostname, or FQDN) used to connect to the Oracle Database server.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-oracledbserverconfiguration.html#cfn-backupexternal-resourceprovider-oracledbserverconfiguration-endpoint
	//
	Endpoint *string `field:"optional" json:"endpoint" yaml:"endpoint"`
}

