package awsagentregistry


// The source that the registry last synchronized the record's skill content from.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   registryRecordSynchronizedSourceProperty := &RegistryRecordSynchronizedSourceProperty{
//   	S3: &S3SynchronizedSourceProperty{
//   		ETag: jsii.String("eTag"),
//   		SynchronizedAt: jsii.String("synchronizedAt"),
//   		VersionId: jsii.String("versionId"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-registryrecordsynchronizedsource.html
//
type CfnRegistryRecordPropsMixin_RegistryRecordSynchronizedSourceProperty struct {
	// An Amazon S3 source that the registry synchronized the skill content from, and the object version that it read.
	//
	// At most one of VersionId and ETag is set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-registryrecordsynchronizedsource.html#cfn-agentregistry-registryrecord-registryrecordsynchronizedsource-s3
	//
	S3 interface{} `field:"optional" json:"s3" yaml:"s3"`
}

