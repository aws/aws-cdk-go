package awsbackupexternal


// Provider configuration for a server host resource (Windows or Linux).
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   serverHostConfigurationProperty := &ServerHostConfigurationProperty{
//   	Endpoint: jsii.String("endpoint"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-serverhostconfiguration.html
//
type CfnResourceProvider_ServerHostConfigurationProperty struct {
	// The network endpoint (IP address, hostname, or FQDN) used to connect to the server host.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-serverhostconfiguration.html#cfn-backupexternal-resourceprovider-serverhostconfiguration-endpoint
	//
	Endpoint *string `field:"required" json:"endpoint" yaml:"endpoint"`
}

