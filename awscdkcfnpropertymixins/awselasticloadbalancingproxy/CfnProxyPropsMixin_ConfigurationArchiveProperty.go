package awselasticloadbalancingproxy


// The configuration archive for the proxy.
//
// This is a bundle of the files referenced by the configuration file.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   configurationArchiveProperty := &ConfigurationArchiveProperty{
//   	ConfigurationBytes: jsii.String("configurationBytes"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-elasticloadbalancingproxy-proxy-configurationarchive.html
//
type CfnProxyPropsMixin_ConfigurationArchiveProperty struct {
	// The base64-encoded contents of the proxy configuration archive.
	//
	// The decoded contents must be a valid ZIP archive with at least one entry. The archive can be at most 10 MB (10,485,760 bytes), with at most 50 entries and at most 50 MB (52,428,800 bytes) of uncompressed content.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-elasticloadbalancingproxy-proxy-configurationarchive.html#cfn-elasticloadbalancingproxy-proxy-configurationarchive-configurationbytes
	//
	ConfigurationBytes *string `field:"optional" json:"configurationBytes" yaml:"configurationBytes"`
}

