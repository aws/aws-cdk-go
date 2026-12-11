package awsfsx


// The destination of the SnapMirror relationship.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   destinationProperty := &DestinationProperty{
//   	VolumeId: jsii.String("volumeId"),
//
//   	// the properties below are optional
//   	Path: jsii.String("path"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-snapmirrorrelationship-destination.html
//
type CfnSnapmirrorRelationship_DestinationProperty struct {
	// The ID of the destination volume.
	//
	// It must be a data-protection (DP) volume.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-snapmirrorrelationship-destination.html#cfn-fsx-snapmirrorrelationship-destination-volumeid
	//
	VolumeId *string `field:"required" json:"volumeId" yaml:"volumeId"`
	// The destination volume, as <svm-name>:<volume-name>.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-snapmirrorrelationship-destination.html#cfn-fsx-snapmirrorrelationship-destination-path
	//
	Path *string `field:"optional" json:"path" yaml:"path"`
}

