package awspcs


// The source location and integrity information for the plugin script.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   jobSubmitScriptSourceProperty := &JobSubmitScriptSourceProperty{
//   	ScriptLocation: jsii.String("scriptLocation"),
//
//   	// the properties below are optional
//   	Checksum: jsii.String("checksum"),
//   	S3VersionId: jsii.String("s3VersionId"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-pcs-cluster-jobsubmitscriptsource.html
//
type CfnCluster_JobSubmitScriptSourceProperty struct {
	// The Amazon S3 URI of the plugin script, in the form `s3://bucket/key`.
	//
	// The identity that calls AWS PCS must be able to read this object.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-pcs-cluster-jobsubmitscriptsource.html#cfn-pcs-cluster-jobsubmitscriptsource-scriptlocation
	//
	ScriptLocation *string `field:"required" json:"scriptLocation" yaml:"scriptLocation"`
	// The SHA-256 checksum of the plugin script, as a 64-character hexadecimal string.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-pcs-cluster-jobsubmitscriptsource.html#cfn-pcs-cluster-jobsubmitscriptsource-checksum
	//
	Checksum *string `field:"optional" json:"checksum" yaml:"checksum"`
	// The version ID of the Amazon S3 object that contains the plugin script.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-pcs-cluster-jobsubmitscriptsource.html#cfn-pcs-cluster-jobsubmitscriptsource-s3versionid
	//
	S3VersionId *string `field:"optional" json:"s3VersionId" yaml:"s3VersionId"`
}

