package awsodb


// Configuration for creating a cross-Region Autonomous Data Guard standby.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   crossRegionDataGuardConfigurationProperty := &CrossRegionDataGuardConfigurationProperty{
//   	SourceAutonomousDatabaseArn: jsii.String("sourceAutonomousDatabaseArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-crossregiondataguardconfiguration.html
//
type CfnAutonomousDatabasePropsMixin_CrossRegionDataGuardConfigurationProperty struct {
	// The ARN of the source Autonomous Database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-crossregiondataguardconfiguration.html#cfn-odb-autonomousdatabase-crossregiondataguardconfiguration-sourceautonomousdatabasearn
	//
	SourceAutonomousDatabaseArn *string `field:"optional" json:"sourceAutonomousDatabaseArn" yaml:"sourceAutonomousDatabaseArn"`
}

