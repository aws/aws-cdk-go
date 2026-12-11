package awsfsx


// The source of the SnapMirror relationship.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   sourceProperty := &SourceProperty{
//   	Path: jsii.String("path"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-snapmirrorrelationship-source.html
//
type CfnSnapmirrorRelationshipPropsMixin_SourceProperty struct {
	// The source volume, as <svm-name>:<volume-name>.
	//
	// For a source on the destination SVM, use that SVM's name. For a source on a peered SVM, use the peer SVM name or its local alias, as seen from the destination SVM.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-snapmirrorrelationship-source.html#cfn-fsx-snapmirrorrelationship-source-path
	//
	Path *string `field:"optional" json:"path" yaml:"path"`
}

