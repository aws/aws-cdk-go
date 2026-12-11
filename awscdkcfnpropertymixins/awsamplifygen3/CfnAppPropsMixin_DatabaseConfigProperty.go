package awsamplifygen3


// Database settings for the environment's backend.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   databaseConfigProperty := &DatabaseConfigProperty{
//   	BackupRetentionDays: jsii.Number(123),
//   	MaxBackendCapacityUnits: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-databaseconfig.html
//
type CfnAppPropsMixin_DatabaseConfigProperty struct {
	// The number of days to keep database backups.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-databaseconfig.html#cfn-amplifygen3-app-databaseconfig-backupretentiondays
	//
	BackupRetentionDays *float64 `field:"optional" json:"backupRetentionDays" yaml:"backupRetentionDays"`
	// The maximum backend capacity units.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-databaseconfig.html#cfn-amplifygen3-app-databaseconfig-maxbackendcapacityunits
	//
	MaxBackendCapacityUnits *float64 `field:"optional" json:"maxBackendCapacityUnits" yaml:"maxBackendCapacityUnits"`
}

