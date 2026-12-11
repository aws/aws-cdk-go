package awsapiportal


// Properties for defining a `CfnDiscoveryEnablement`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnDiscoveryEnablementProps := &CfnDiscoveryEnablementProps{
//   	Id: jsii.String("id"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-discoveryenablement.html
//
type CfnDiscoveryEnablementProps struct {
	// The ARN of the account discovery configuration or organization discovery configuration to run discovery for.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-discoveryenablement.html#cfn-apiportal-discoveryenablement-id
	//
	Id *string `field:"required" json:"id" yaml:"id"`
}

