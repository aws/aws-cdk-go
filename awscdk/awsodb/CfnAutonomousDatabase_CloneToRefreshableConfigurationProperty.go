package awsodb


// Configuration for creating a refreshable clone.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cloneToRefreshableConfigurationProperty := &CloneToRefreshableConfigurationProperty{
//   	SourceAutonomousDatabaseId: jsii.String("sourceAutonomousDatabaseId"),
//
//   	// the properties below are optional
//   	AutoRefreshFrequencyInSeconds: jsii.Number(123),
//   	AutoRefreshPointLagInSeconds: jsii.Number(123),
//   	CloneType: jsii.String("cloneType"),
//   	OpenMode: jsii.String("openMode"),
//   	RefreshableMode: jsii.String("refreshableMode"),
//   	TimeOfAutoRefreshStart: jsii.String("timeOfAutoRefreshStart"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-clonetorefreshableconfiguration.html
//
type CfnAutonomousDatabase_CloneToRefreshableConfigurationProperty struct {
	// The ID or ARN of the source Autonomous Database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-clonetorefreshableconfiguration.html#cfn-odb-autonomousdatabase-clonetorefreshableconfiguration-sourceautonomousdatabaseid
	//
	SourceAutonomousDatabaseId *string `field:"required" json:"sourceAutonomousDatabaseId" yaml:"sourceAutonomousDatabaseId"`
	// The frequency of automatic refresh, in seconds.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-clonetorefreshableconfiguration.html#cfn-odb-autonomousdatabase-clonetorefreshableconfiguration-autorefreshfrequencyinseconds
	//
	AutoRefreshFrequencyInSeconds *float64 `field:"optional" json:"autoRefreshFrequencyInSeconds" yaml:"autoRefreshFrequencyInSeconds"`
	// The maximum lag for automatic refresh, in seconds.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-clonetorefreshableconfiguration.html#cfn-odb-autonomousdatabase-clonetorefreshableconfiguration-autorefreshpointlaginseconds
	//
	AutoRefreshPointLagInSeconds *float64 `field:"optional" json:"autoRefreshPointLagInSeconds" yaml:"autoRefreshPointLagInSeconds"`
	// The type of clone to create.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-clonetorefreshableconfiguration.html#cfn-odb-autonomousdatabase-clonetorefreshableconfiguration-clonetype
	//
	CloneType *string `field:"optional" json:"cloneType" yaml:"cloneType"`
	// The open mode of the clone.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-clonetorefreshableconfiguration.html#cfn-odb-autonomousdatabase-clonetorefreshableconfiguration-openmode
	//
	OpenMode *string `field:"optional" json:"openMode" yaml:"openMode"`
	// The refresh mode of the clone.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-clonetorefreshableconfiguration.html#cfn-odb-autonomousdatabase-clonetorefreshableconfiguration-refreshablemode
	//
	RefreshableMode *string `field:"optional" json:"refreshableMode" yaml:"refreshableMode"`
	// The time at which automatic refresh starts.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-clonetorefreshableconfiguration.html#cfn-odb-autonomousdatabase-clonetorefreshableconfiguration-timeofautorefreshstart
	//
	TimeOfAutoRefreshStart *string `field:"optional" json:"timeOfAutoRefreshStart" yaml:"timeOfAutoRefreshStart"`
}

