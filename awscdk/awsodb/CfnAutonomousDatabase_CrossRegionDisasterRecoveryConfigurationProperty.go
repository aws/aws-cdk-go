package awsodb


// Configuration for creating a cross-Region disaster recovery peer.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   crossRegionDisasterRecoveryConfigurationProperty := &CrossRegionDisasterRecoveryConfigurationProperty{
//   	RemoteDisasterRecoveryType: jsii.String("remoteDisasterRecoveryType"),
//   	SourceAutonomousDatabaseArn: jsii.String("sourceAutonomousDatabaseArn"),
//
//   	// the properties below are optional
//   	IsReplicateAutomaticBackups: jsii.Boolean(false),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-crossregiondisasterrecoveryconfiguration.html
//
type CfnAutonomousDatabase_CrossRegionDisasterRecoveryConfigurationProperty struct {
	// The type of disaster recovery.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-crossregiondisasterrecoveryconfiguration.html#cfn-odb-autonomousdatabase-crossregiondisasterrecoveryconfiguration-remotedisasterrecoverytype
	//
	RemoteDisasterRecoveryType *string `field:"required" json:"remoteDisasterRecoveryType" yaml:"remoteDisasterRecoveryType"`
	// The ARN of the source Autonomous Database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-crossregiondisasterrecoveryconfiguration.html#cfn-odb-autonomousdatabase-crossregiondisasterrecoveryconfiguration-sourceautonomousdatabasearn
	//
	SourceAutonomousDatabaseArn *string `field:"required" json:"sourceAutonomousDatabaseArn" yaml:"sourceAutonomousDatabaseArn"`
	// Indicates whether automatic backups are replicated to the peer.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-crossregiondisasterrecoveryconfiguration.html#cfn-odb-autonomousdatabase-crossregiondisasterrecoveryconfiguration-isreplicateautomaticbackups
	//
	IsReplicateAutomaticBackups interface{} `field:"optional" json:"isReplicateAutomaticBackups" yaml:"isReplicateAutomaticBackups"`
}

