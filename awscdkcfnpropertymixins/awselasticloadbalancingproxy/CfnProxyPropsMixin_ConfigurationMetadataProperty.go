package awselasticloadbalancingproxy


// Metadata describing the currently applied proxy configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   configurationMetadataProperty := &ConfigurationMetadataProperty{
//   	ConfigArchiveHash: jsii.String("configArchiveHash"),
//   	ConfigArchiveLastUpdatedAt: jsii.String("configArchiveLastUpdatedAt"),
//   	ConfigFileHash: jsii.String("configFileHash"),
//   	ConfigFileLastUpdatedAt: jsii.String("configFileLastUpdatedAt"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-elasticloadbalancingproxy-proxy-configurationmetadata.html
//
type CfnProxyPropsMixin_ConfigurationMetadataProperty struct {
	// The hash of the currently applied configuration archive.
	//
	// Absent when the proxy does not have a configuration archive.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-elasticloadbalancingproxy-proxy-configurationmetadata.html#cfn-elasticloadbalancingproxy-proxy-configurationmetadata-configarchivehash
	//
	ConfigArchiveHash *string `field:"optional" json:"configArchiveHash" yaml:"configArchiveHash"`
	// The time when the configuration archive was last updated.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-elasticloadbalancingproxy-proxy-configurationmetadata.html#cfn-elasticloadbalancingproxy-proxy-configurationmetadata-configarchivelastupdatedat
	//
	ConfigArchiveLastUpdatedAt *string `field:"optional" json:"configArchiveLastUpdatedAt" yaml:"configArchiveLastUpdatedAt"`
	// The hash of the currently applied configuration file.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-elasticloadbalancingproxy-proxy-configurationmetadata.html#cfn-elasticloadbalancingproxy-proxy-configurationmetadata-configfilehash
	//
	ConfigFileHash *string `field:"optional" json:"configFileHash" yaml:"configFileHash"`
	// The time when the configuration file was last updated.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-elasticloadbalancingproxy-proxy-configurationmetadata.html#cfn-elasticloadbalancingproxy-proxy-configurationmetadata-configfilelastupdatedat
	//
	ConfigFileLastUpdatedAt *string `field:"optional" json:"configFileLastUpdatedAt" yaml:"configFileLastUpdatedAt"`
}

