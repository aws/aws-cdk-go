package awsbackupexternal


// Provider configuration for an Oracle RAC cluster resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   oracledbClusterConfigurationProperty := &OracledbClusterConfigurationProperty{
//   	Endpoint: jsii.String("endpoint"),
//
//   	// the properties below are optional
//   	AlternativeEndpoint: jsii.String("alternativeEndpoint"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-oracledbclusterconfiguration.html
//
type CfnResourceProvider_OracledbClusterConfigurationProperty struct {
	// The SCAN endpoint used to connect to the cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-oracledbclusterconfiguration.html#cfn-backupexternal-resourceprovider-oracledbclusterconfiguration-endpoint
	//
	Endpoint *string `field:"required" json:"endpoint" yaml:"endpoint"`
	// Alternative endpoint used if the SCAN endpoint is not directly reachable.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-oracledbclusterconfiguration.html#cfn-backupexternal-resourceprovider-oracledbclusterconfiguration-alternativeendpoint
	//
	AlternativeEndpoint *string `field:"optional" json:"alternativeEndpoint" yaml:"alternativeEndpoint"`
}

