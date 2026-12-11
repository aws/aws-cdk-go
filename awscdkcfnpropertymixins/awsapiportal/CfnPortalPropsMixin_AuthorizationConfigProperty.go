package awsapiportal


// Exactly one of the members is set: None for no authorization, or CognitoConfig for Amazon Cognito.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var none interface{}
//
//   authorizationConfigProperty := &AuthorizationConfigProperty{
//   	CognitoConfig: &CognitoConfigProperty{
//   		AppClientId: jsii.String("appClientId"),
//   		UserPoolArn: jsii.String("userPoolArn"),
//   		UserPoolDomain: jsii.String("userPoolDomain"),
//   	},
//   	None: none,
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-authorizationconfig.html
//
type CfnPortalPropsMixin_AuthorizationConfigProperty struct {
	// The configuration for using Amazon Cognito user pools to control access to your portal.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-authorizationconfig.html#cfn-apiportal-portal-authorizationconfig-cognitoconfig
	//
	CognitoConfig interface{} `field:"optional" json:"cognitoConfig" yaml:"cognitoConfig"`
	// Provide no authorization for your portal.
	//
	// This makes your portal publicly accessible on the web.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-authorizationconfig.html#cfn-apiportal-portal-authorizationconfig-none
	//
	None interface{} `field:"optional" json:"none" yaml:"none"`
}

