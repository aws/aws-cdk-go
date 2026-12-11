package awsapiportal


// The configuration for using Amazon Cognito user pools to control access to your portal.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cognitoConfigProperty := &CognitoConfigProperty{
//   	AppClientId: jsii.String("appClientId"),
//   	UserPoolArn: jsii.String("userPoolArn"),
//   	UserPoolDomain: jsii.String("userPoolDomain"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-cognitoconfig.html
//
type CfnPortal_CognitoConfigProperty struct {
	// The app client ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-cognitoconfig.html#cfn-apiportal-portal-cognitoconfig-appclientid
	//
	AppClientId *string `field:"required" json:"appClientId" yaml:"appClientId"`
	// The user pool ARN.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-cognitoconfig.html#cfn-apiportal-portal-cognitoconfig-userpoolarn
	//
	UserPoolArn *string `field:"required" json:"userPoolArn" yaml:"userPoolArn"`
	// The user pool domain.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-cognitoconfig.html#cfn-apiportal-portal-cognitoconfig-userpooldomain
	//
	UserPoolDomain *string `field:"required" json:"userPoolDomain" yaml:"userPoolDomain"`
}

