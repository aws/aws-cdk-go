package awsagentregistry


// URL-based source of agent skills content.
//
// With an s3:// URL, the registry reads the Amazon S3 object when the record is created, and again whenever the URL, the credential provider or the bucket owner changes. Each read replaces the SKILL.md Data and sets the record's Name and Description from the name and description in the SKILL.md frontmatter, so set Name and Description to the same values and don't set SkillMd Data. An https:// URL is a reference URL that the registry doesn't synchronize from: where Amazon S3 skill synchronization is available, the registry accepts an https:// URL only on a record that already stores it, with the content provided inline in SkillMd Data.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   skillMdSourceFromUrlProperty := &SkillMdSourceFromUrlProperty{
//   	Url: jsii.String("url"),
//
//   	// the properties below are optional
//   	CredentialProviderConfigurations: &[]interface{}{
//   		&SkillSourceCredentialProviderConfigurationProperty{
//   			CredentialProvider: &SkillSourceCredentialProviderUnionProperty{
//   				IamCredentialProvider: &RegistryRecordIamCredentialProviderProperty{
//   					Region: jsii.String("region"),
//   					RoleArn: jsii.String("roleArn"),
//   					Service: jsii.String("service"),
//   				},
//   			},
//   			CredentialProviderType: jsii.String("credentialProviderType"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-skillmdsourcefromurl.html
//
type CfnRegistryRecord_SkillMdSourceFromUrlProperty struct {
	// The URL of the source.
	//
	// For synchronization, specify an s3://<bucket>/<key> URL that names one object in a bucket in the same AWS Region as the registry: a SKILL.md object for SkillMd, or a skill package ZIP object for SkillPackage.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-skillmdsourcefromurl.html#cfn-agentregistry-registryrecord-skillmdsourcefromurl-url
	//
	Url *string `field:"required" json:"url" yaml:"url"`
	// The credential provider that the registry uses to read the source.
	//
	// For an Amazon S3 source, specify an IAM role in your account that the agent-registry.amazonaws.com service principal can assume and that can read the object. Omit it to read a public object, and set SourceConfiguration.S3.BucketOwnerAccountId instead.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-skillmdsourcefromurl.html#cfn-agentregistry-registryrecord-skillmdsourcefromurl-credentialproviderconfigurations
	//
	CredentialProviderConfigurations interface{} `field:"optional" json:"credentialProviderConfigurations" yaml:"credentialProviderConfigurations"`
}

