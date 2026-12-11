package awscloudextensions


// Controls which extension version this entry tracks and how it adopts new releases.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   versionPolicyProperty := &VersionPolicyProperty{
//   	UpdateStrategy: jsii.String("updateStrategy"),
//   	VersionSelector: jsii.String("versionSelector"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-versionpolicy.html
//
type CfnProfileEntryPropsMixin_VersionPolicyProperty struct {
	// The update strategy to use when a new extension version is available.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-versionpolicy.html#cfn-cloudextensions-profileentry-versionpolicy-updatestrategy
	//
	UpdateStrategy *string `field:"optional" json:"updateStrategy" yaml:"updateStrategy"`
	// An optional version selector that constrains which extension versions are eligible.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-versionpolicy.html#cfn-cloudextensions-profileentry-versionpolicy-versionselector
	//
	VersionSelector *string `field:"optional" json:"versionSelector" yaml:"versionSelector"`
}

