package awsbackupexternal


// Provider configuration for an Oracle RAC cluster resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   oracledbClusterConfigurationProperty := &OracledbClusterConfigurationProperty{
//   	AlternativeEndpoint: jsii.String("alternativeEndpoint"),
//   	Endpoint: jsii.String("endpoint"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-oracledbclusterconfiguration.html
//
type CfnResourceProviderPropsMixin_OracledbClusterConfigurationProperty struct {
	// Alternative endpoint used if the SCAN endpoint is not directly reachable.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-oracledbclusterconfiguration.html#cfn-backupexternal-resourceprovider-oracledbclusterconfiguration-alternativeendpoint
	//
	AlternativeEndpoint *string `field:"optional" json:"alternativeEndpoint" yaml:"alternativeEndpoint"`
	// The SCAN endpoint used to connect to the cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-oracledbclusterconfiguration.html#cfn-backupexternal-resourceprovider-oracledbclusterconfiguration-endpoint
	//
	Endpoint *string `field:"optional" json:"endpoint" yaml:"endpoint"`
}

