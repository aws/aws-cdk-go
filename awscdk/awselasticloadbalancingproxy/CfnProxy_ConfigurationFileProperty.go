package awselasticloadbalancingproxy


// The configuration file for the proxy.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   configurationFileProperty := &ConfigurationFileProperty{
//   	ConfigurationBytes: jsii.String("configurationBytes"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-elasticloadbalancingproxy-proxy-configurationfile.html
//
type CfnProxy_ConfigurationFileProperty struct {
	// The base64-encoded contents of the proxy configuration file.
	//
	// The decoded contents must be a valid Envoy bootstrap configuration for the requested proxy version, and can be at most 128 KB (131,072 bytes).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-elasticloadbalancingproxy-proxy-configurationfile.html#cfn-elasticloadbalancingproxy-proxy-configurationfile-configurationbytes
	//
	ConfigurationBytes *string `field:"required" json:"configurationBytes" yaml:"configurationBytes"`
}

