package awsapiportal


// Properties for CfnDiscoveryEnablementPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnDiscoveryEnablementMixinProps := &CfnDiscoveryEnablementMixinProps{
//   	Id: jsii.String("id"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-discoveryenablement.html
//
type CfnDiscoveryEnablementMixinProps struct {
	// The ARN of the account discovery configuration or organization discovery configuration to run discovery for.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-discoveryenablement.html#cfn-apiportal-discoveryenablement-id
	//
	Id *string `field:"optional" json:"id" yaml:"id"`
}

