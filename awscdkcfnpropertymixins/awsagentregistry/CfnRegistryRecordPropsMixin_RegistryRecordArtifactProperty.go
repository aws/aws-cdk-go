package awsagentregistry


// The skill package that the registry stores for the record.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   registryRecordArtifactProperty := &RegistryRecordArtifactProperty{
//   	Sha256: jsii.String("sha256"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-registryrecordartifact.html
//
type CfnRegistryRecordPropsMixin_RegistryRecordArtifactProperty struct {
	// The SHA-256 checksum of the skill package, as 64 lowercase hexadecimal characters.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-registryrecordartifact.html#cfn-agentregistry-registryrecord-registryrecordartifact-sha256
	//
	Sha256 *string `field:"optional" json:"sha256" yaml:"sha256"`
}

