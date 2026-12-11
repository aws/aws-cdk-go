package awsapiportal


// Properties for CfnPortalPublicationPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnPortalPublicationMixinProps := &CfnPortalPublicationMixinProps{
//   	ChangeToken: jsii.String("changeToken"),
//   	Description: jsii.String("description"),
//   	PortalArn: jsii.String("portalArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-portalpublication.html
//
type CfnPortalPublicationMixinProps struct {
	// Customer-supplied change-trigger string.
	//
	// Any change forces a republish on UpdateHandler. Customers may set this to a literal token, a CFN parameter, or a Fn::Sub-composed string (for example, a concatenation of dependent resources' UpdatedAt attributes) to chain republish through CFN's dependency graph.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-portalpublication.html#cfn-apiportal-portalpublication-changetoken
	//
	ChangeToken *string `field:"optional" json:"changeToken" yaml:"changeToken"`
	// A description of the changes made in this published version.
	//
	// Forwarded to PublishPortal.description.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-portalpublication.html#cfn-apiportal-portalpublication-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The ARN of the parent portal that this PortalPublication targets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-portalpublication.html#cfn-apiportal-portalpublication-portalarn
	//
	PortalArn *string `field:"optional" json:"portalArn" yaml:"portalArn"`
}

