package awsagentregistry


// The provider-specific settings of a skill source.
//
// Specify the member that matches the source's provider, such as S3 for an Amazon S3 source.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   agentSkillsSourceConfigurationProperty := &AgentSkillsSourceConfigurationProperty{
//   	S3: &S3SourceConfigurationProperty{
//   		BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-agentskillssourceconfiguration.html
//
type CfnRegistryRecordPropsMixin_AgentSkillsSourceConfigurationProperty struct {
	// The settings of a skill source that the registry reads from Amazon S3.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-agentskillssourceconfiguration.html#cfn-agentregistry-registryrecord-agentskillssourceconfiguration-s3
	//
	S3 interface{} `field:"optional" json:"s3" yaml:"s3"`
}

