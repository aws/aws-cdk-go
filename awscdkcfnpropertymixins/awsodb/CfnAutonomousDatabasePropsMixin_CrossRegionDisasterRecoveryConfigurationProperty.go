package awsodb


// Configuration for creating a cross-Region disaster recovery peer.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   crossRegionDisasterRecoveryConfigurationProperty := &CrossRegionDisasterRecoveryConfigurationProperty{
//   	IsReplicateAutomaticBackups: jsii.Boolean(false),
//   	RemoteDisasterRecoveryType: jsii.String("remoteDisasterRecoveryType"),
//   	SourceAutonomousDatabaseArn: jsii.String("sourceAutonomousDatabaseArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-crossregiondisasterrecoveryconfiguration.html
//
type CfnAutonomousDatabasePropsMixin_CrossRegionDisasterRecoveryConfigurationProperty struct {
	// Indicates whether automatic backups are replicated to the peer.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-crossregiondisasterrecoveryconfiguration.html#cfn-odb-autonomousdatabase-crossregiondisasterrecoveryconfiguration-isreplicateautomaticbackups
	//
	IsReplicateAutomaticBackups interface{} `field:"optional" json:"isReplicateAutomaticBackups" yaml:"isReplicateAutomaticBackups"`
	// The type of disaster recovery.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-crossregiondisasterrecoveryconfiguration.html#cfn-odb-autonomousdatabase-crossregiondisasterrecoveryconfiguration-remotedisasterrecoverytype
	//
	RemoteDisasterRecoveryType *string `field:"optional" json:"remoteDisasterRecoveryType" yaml:"remoteDisasterRecoveryType"`
	// The ARN of the source Autonomous Database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-crossregiondisasterrecoveryconfiguration.html#cfn-odb-autonomousdatabase-crossregiondisasterrecoveryconfiguration-sourceautonomousdatabasearn
	//
	SourceAutonomousDatabaseArn *string `field:"optional" json:"sourceAutonomousDatabaseArn" yaml:"sourceAutonomousDatabaseArn"`
}

