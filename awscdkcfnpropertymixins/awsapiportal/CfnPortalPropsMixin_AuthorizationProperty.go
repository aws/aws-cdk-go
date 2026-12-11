package awsapiportal


// Represents an authorization configuration for a portal.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var none interface{}
//
//   authorizationProperty := &AuthorizationProperty{
//   	AuthorizationConfig: &AuthorizationConfigProperty{
//   		CognitoConfig: &CognitoConfigProperty{
//   			AppClientId: jsii.String("appClientId"),
//   			UserPoolArn: jsii.String("userPoolArn"),
//   			UserPoolDomain: jsii.String("userPoolDomain"),
//   		},
//   		None: none,
//   	},
//   	FineGrainedAccessControl: jsii.String("fineGrainedAccessControl"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-authorization.html
//
type CfnPortalPropsMixin_AuthorizationProperty struct {
	// Exactly one of the members is set: None for no authorization, or CognitoConfig for Amazon Cognito.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-authorization.html#cfn-apiportal-portal-authorization-authorizationconfig
	//
	AuthorizationConfig interface{} `field:"optional" json:"authorizationConfig" yaml:"authorizationConfig"`
	// Whether fine-grained access control is enforced for the portal.
	//
	// No default: the template states the posture explicitly.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-authorization.html#cfn-apiportal-portal-authorization-finegrainedaccesscontrol
	//
	FineGrainedAccessControl *string `field:"optional" json:"fineGrainedAccessControl" yaml:"fineGrainedAccessControl"`
}

