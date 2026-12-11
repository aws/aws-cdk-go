package awsodb


// The connection strings for the Autonomous Database.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   autonomousDatabaseConnectionStringsProperty := &AutonomousDatabaseConnectionStringsProperty{
//   	Dedicated: jsii.String("dedicated"),
//   	High: jsii.String("high"),
//   	Low: jsii.String("low"),
//   	Medium: jsii.String("medium"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-autonomousdatabaseconnectionstrings.html
//
type CfnAutonomousDatabasePropsMixin_AutonomousDatabaseConnectionStringsProperty struct {
	// The dedicated connection string.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-autonomousdatabaseconnectionstrings.html#cfn-odb-autonomousdatabase-autonomousdatabaseconnectionstrings-dedicated
	//
	Dedicated *string `field:"optional" json:"dedicated" yaml:"dedicated"`
	// The high connection string.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-autonomousdatabaseconnectionstrings.html#cfn-odb-autonomousdatabase-autonomousdatabaseconnectionstrings-high
	//
	High *string `field:"optional" json:"high" yaml:"high"`
	// The low connection string.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-autonomousdatabaseconnectionstrings.html#cfn-odb-autonomousdatabase-autonomousdatabaseconnectionstrings-low
	//
	Low *string `field:"optional" json:"low" yaml:"low"`
	// The medium connection string.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-autonomousdatabaseconnectionstrings.html#cfn-odb-autonomousdatabase-autonomousdatabaseconnectionstrings-medium
	//
	Medium *string `field:"optional" json:"medium" yaml:"medium"`
}

