package awsodb


// Oracle APEX Application Development details.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   autonomousDatabaseApexProperty := &AutonomousDatabaseApexProperty{
//   	ApexVersion: jsii.String("apexVersion"),
//   	OrdsVersion: jsii.String("ordsVersion"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-autonomousdatabaseapex.html
//
type CfnAutonomousDatabasePropsMixin_AutonomousDatabaseApexProperty struct {
	// The Oracle APEX version.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-autonomousdatabaseapex.html#cfn-odb-autonomousdatabase-autonomousdatabaseapex-apexversion
	//
	ApexVersion *string `field:"optional" json:"apexVersion" yaml:"apexVersion"`
	// The Oracle REST Data Services (ORDS) version.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-autonomousdatabaseapex.html#cfn-odb-autonomousdatabase-autonomousdatabaseapex-ordsversion
	//
	OrdsVersion *string `field:"optional" json:"ordsVersion" yaml:"ordsVersion"`
}

