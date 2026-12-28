package awsbedrockagentcore


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   svidCredentialProviderProperty := &SvidCredentialProviderProperty{
//   	Audiences: &[]*string{
//   		jsii.String("audiences"),
//   	},
//   	SigningAlgorithm: jsii.String("signingAlgorithm"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gatewaytarget-svidcredentialprovider.html
//
type CfnGatewayTargetPropsMixin_SvidCredentialProviderProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gatewaytarget-svidcredentialprovider.html#cfn-bedrockagentcore-gatewaytarget-svidcredentialprovider-audiences
	//
	Audiences *[]*string `field:"optional" json:"audiences" yaml:"audiences"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gatewaytarget-svidcredentialprovider.html#cfn-bedrockagentcore-gatewaytarget-svidcredentialprovider-signingalgorithm
	//
	SigningAlgorithm *string `field:"optional" json:"signingAlgorithm" yaml:"signingAlgorithm"`
}

