package awsobservabilityadmin


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   destinationProfilesConfigurationProperty := &DestinationProfilesConfigurationProperty{
//   	BackupConfiguration: &ProfilesBackupConfigurationProperty{
//   		Region: jsii.String("region"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-organizationcentralizationrule-destinationprofilesconfiguration.html
//
type CfnOrganizationCentralizationRulePropsMixin_DestinationProfilesConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-organizationcentralizationrule-destinationprofilesconfiguration.html#cfn-observabilityadmin-organizationcentralizationrule-destinationprofilesconfiguration-backupconfiguration
	//
	BackupConfiguration interface{} `field:"optional" json:"backupConfiguration" yaml:"backupConfiguration"`
}

