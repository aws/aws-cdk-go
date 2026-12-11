package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var credentialProviderSelf interface{}
//   var iamIdentityCenter interface{}
//
//   subjectTokenSourceConfigurationProperty := &SubjectTokenSourceConfigurationProperty{
//   	CredentialProvider: jsii.String("credentialProvider"),
//   	CredentialProviderSelf: credentialProviderSelf,
//   	IamIdentityCenter: iamIdentityCenter,
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-subjecttokensourceconfiguration.html
//
type CfnCredentialProviderPropsMixin_SubjectTokenSourceConfigurationProperty struct {
	// Amazon Resource Name of a credential provider.
	//
	// Service-generated and stable for the life of
	// the provider. The ARN embeds the parent pool, so it identifies the provider on its own without
	// a separate pool identifier. Use it in IAM policies and anywhere an operation accepts a
	// credential provider identifier.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-subjecttokensourceconfiguration.html#cfn-credentialbroker-credentialprovider-subjecttokensourceconfiguration-credentialprovider
	//
	CredentialProvider *string `field:"optional" json:"credentialProvider" yaml:"credentialProvider"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-subjecttokensourceconfiguration.html#cfn-credentialbroker-credentialprovider-subjecttokensourceconfiguration-credentialproviderself
	//
	CredentialProviderSelf interface{} `field:"optional" json:"credentialProviderSelf" yaml:"credentialProviderSelf"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-subjecttokensourceconfiguration.html#cfn-credentialbroker-credentialprovider-subjecttokensourceconfiguration-iamidentitycenter
	//
	IamIdentityCenter interface{} `field:"optional" json:"iamIdentityCenter" yaml:"iamIdentityCenter"`
}

