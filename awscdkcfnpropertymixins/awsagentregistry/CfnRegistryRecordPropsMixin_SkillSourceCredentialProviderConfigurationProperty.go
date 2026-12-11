package awsagentregistry


// A credential provider configuration that the registry uses to read an agent skills source.
//
// An Amazon S3 source takes an IAM role.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   skillSourceCredentialProviderConfigurationProperty := &SkillSourceCredentialProviderConfigurationProperty{
//   	CredentialProvider: &SkillSourceCredentialProviderUnionProperty{
//   		IamCredentialProvider: &RegistryRecordIamCredentialProviderProperty{
//   			Region: jsii.String("region"),
//   			RoleArn: jsii.String("roleArn"),
//   			Service: jsii.String("service"),
//   		},
//   	},
//   	CredentialProviderType: jsii.String("credentialProviderType"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-skillsourcecredentialproviderconfiguration.html
//
type CfnRegistryRecordPropsMixin_SkillSourceCredentialProviderConfigurationProperty struct {
	// The credential provider details of an agent skills source.
	//
	// Specify IamCredentialProvider.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-skillsourcecredentialproviderconfiguration.html#cfn-agentregistry-registryrecord-skillsourcecredentialproviderconfiguration-credentialprovider
	//
	CredentialProvider interface{} `field:"optional" json:"credentialProvider" yaml:"credentialProvider"`
	// The type of the credential provider.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-skillsourcecredentialproviderconfiguration.html#cfn-agentregistry-registryrecord-skillsourcecredentialproviderconfiguration-credentialprovidertype
	//
	CredentialProviderType *string `field:"optional" json:"credentialProviderType" yaml:"credentialProviderType"`
}

