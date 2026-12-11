package awsagentregistry


// The credential provider details of an agent skills source.
//
// Specify IamCredentialProvider.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   skillSourceCredentialProviderUnionProperty := &SkillSourceCredentialProviderUnionProperty{
//   	IamCredentialProvider: &RegistryRecordIamCredentialProviderProperty{
//   		Region: jsii.String("region"),
//   		RoleArn: jsii.String("roleArn"),
//   		Service: jsii.String("service"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-skillsourcecredentialproviderunion.html
//
type CfnRegistryRecordPropsMixin_SkillSourceCredentialProviderUnionProperty struct {
	// IAM credential provider configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-skillsourcecredentialproviderunion.html#cfn-agentregistry-registryrecord-skillsourcecredentialproviderunion-iamcredentialprovider
	//
	IamCredentialProvider interface{} `field:"optional" json:"iamCredentialProvider" yaml:"iamCredentialProvider"`
}

