package awsodb


// The long-term backup schedule configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   longTermBackupScheduleProperty := &LongTermBackupScheduleProperty{
//   	IsDisabled: jsii.Boolean(false),
//   	RepeatCadence: jsii.String("repeatCadence"),
//   	RetentionPeriodInDays: jsii.Number(123),
//   	TimeOfBackup: jsii.String("timeOfBackup"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-longtermbackupschedule.html
//
type CfnAutonomousDatabasePropsMixin_LongTermBackupScheduleProperty struct {
	// Indicates whether the long-term backup schedule is disabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-longtermbackupschedule.html#cfn-odb-autonomousdatabase-longtermbackupschedule-isdisabled
	//
	IsDisabled interface{} `field:"optional" json:"isDisabled" yaml:"isDisabled"`
	// The repeat cadence of the long-term backup schedule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-longtermbackupschedule.html#cfn-odb-autonomousdatabase-longtermbackupschedule-repeatcadence
	//
	RepeatCadence *string `field:"optional" json:"repeatCadence" yaml:"repeatCadence"`
	// The retention period, in days, for long-term backups.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-longtermbackupschedule.html#cfn-odb-autonomousdatabase-longtermbackupschedule-retentionperiodindays
	//
	RetentionPeriodInDays *float64 `field:"optional" json:"retentionPeriodInDays" yaml:"retentionPeriodInDays"`
	// The time of the backup.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-longtermbackupschedule.html#cfn-odb-autonomousdatabase-longtermbackupschedule-timeofbackup
	//
	TimeOfBackup *string `field:"optional" json:"timeOfBackup" yaml:"timeOfBackup"`
}

