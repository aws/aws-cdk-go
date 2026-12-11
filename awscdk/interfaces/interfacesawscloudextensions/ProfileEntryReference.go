package interfacesawscloudextensions


// A reference to a ProfileEntry resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   profileEntryReference := &ProfileEntryReference{
//   	ProfileEntryArn: jsii.String("profileEntryArn"),
//   }
//
type ProfileEntryReference struct {
	// The Arn of the ProfileEntry resource.
	ProfileEntryArn *string `field:"required" json:"profileEntryArn" yaml:"profileEntryArn"`
}

