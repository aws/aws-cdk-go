package awsagentregistry


// An Amazon S3 source that the registry synchronized the skill content from, and the object version that it read.
//
// At most one of VersionId and ETag is set.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   s3SynchronizedSourceProperty := &S3SynchronizedSourceProperty{
//   	SynchronizedAt: jsii.String("synchronizedAt"),
//
//   	// the properties below are optional
//   	ETag: jsii.String("eTag"),
//   	VersionId: jsii.String("versionId"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-s3synchronizedsource.html
//
type CfnRegistryRecord_S3SynchronizedSourceProperty struct {
	// The timestamp when the registry read the source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-s3synchronizedsource.html#cfn-agentregistry-registryrecord-s3synchronizedsource-synchronizedat
	//
	SynchronizedAt *string `field:"required" json:"synchronizedAt" yaml:"synchronizedAt"`
	// The entity tag (ETag) of the object that the registry read, without quotes, when the object has no version ID.
	//
	// Not recorded for a SKILL.md source on a registry that is encrypted with a customer managed key.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-s3synchronizedsource.html#cfn-agentregistry-registryrecord-s3synchronizedsource-etag
	//
	ETag *string `field:"optional" json:"eTag" yaml:"eTag"`
	// The version ID of the object that the registry read.
	//
	// Absent when the bucket isn't versioned.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-s3synchronizedsource.html#cfn-agentregistry-registryrecord-s3synchronizedsource-versionid
	//
	VersionId *string `field:"optional" json:"versionId" yaml:"versionId"`
}

