package awsobservabilityadmin


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   sourceProfilesConfigurationProperty := &SourceProfilesConfigurationProperty{
//   	ProfilesSelectionCriteria: jsii.String("profilesSelectionCriteria"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-organizationcentralizationrule-sourceprofilesconfiguration.html
//
type CfnOrganizationCentralizationRulePropsMixin_SourceProfilesConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-organizationcentralizationrule-sourceprofilesconfiguration.html#cfn-observabilityadmin-organizationcentralizationrule-sourceprofilesconfiguration-profilesselectioncriteria
	//
	ProfilesSelectionCriteria *string `field:"optional" json:"profilesSelectionCriteria" yaml:"profilesSelectionCriteria"`
}

