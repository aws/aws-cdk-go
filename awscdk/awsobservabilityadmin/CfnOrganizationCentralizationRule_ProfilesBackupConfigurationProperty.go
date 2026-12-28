package awsobservabilityadmin


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   profilesBackupConfigurationProperty := &ProfilesBackupConfigurationProperty{
//   	Region: jsii.String("region"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-organizationcentralizationrule-profilesbackupconfiguration.html
//
type CfnOrganizationCentralizationRule_ProfilesBackupConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-organizationcentralizationrule-profilesbackupconfiguration.html#cfn-observabilityadmin-organizationcentralizationrule-profilesbackupconfiguration-region
	//
	Region *string `field:"required" json:"region" yaml:"region"`
}

