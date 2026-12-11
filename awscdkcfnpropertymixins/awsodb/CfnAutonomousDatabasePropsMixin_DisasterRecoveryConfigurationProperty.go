package awsodb


// The disaster recovery configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   disasterRecoveryConfigurationProperty := &DisasterRecoveryConfigurationProperty{
//   	DisasterRecoveryType: jsii.String("disasterRecoveryType"),
//   	IsReplicateAutomaticBackups: jsii.Boolean(false),
//   	IsSnapshotStandby: jsii.Boolean(false),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-disasterrecoveryconfiguration.html
//
type CfnAutonomousDatabasePropsMixin_DisasterRecoveryConfigurationProperty struct {
	// The type of disaster recovery.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-disasterrecoveryconfiguration.html#cfn-odb-autonomousdatabase-disasterrecoveryconfiguration-disasterrecoverytype
	//
	DisasterRecoveryType *string `field:"optional" json:"disasterRecoveryType" yaml:"disasterRecoveryType"`
	// Indicates whether automatic backups are replicated.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-disasterrecoveryconfiguration.html#cfn-odb-autonomousdatabase-disasterrecoveryconfiguration-isreplicateautomaticbackups
	//
	IsReplicateAutomaticBackups interface{} `field:"optional" json:"isReplicateAutomaticBackups" yaml:"isReplicateAutomaticBackups"`
	// Indicates whether the standby is a snapshot standby.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-disasterrecoveryconfiguration.html#cfn-odb-autonomousdatabase-disasterrecoveryconfiguration-issnapshotstandby
	//
	IsSnapshotStandby interface{} `field:"optional" json:"isSnapshotStandby" yaml:"isSnapshotStandby"`
}

