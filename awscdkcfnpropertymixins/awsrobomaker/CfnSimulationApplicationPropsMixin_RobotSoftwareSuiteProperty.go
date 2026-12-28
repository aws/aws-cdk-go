package awsrobomaker


// Information about a robot software suite.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_robomaker as robomaker } from '@aws-cdk/cfn-property-mixins';
//   const robotSoftwareSuiteProperty: robomaker.CfnSimulationApplicationPropsMixin.RobotSoftwareSuiteProperty = {
//     name: 'name',
//     version: 'version',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-robomaker-simulationapplication-robotsoftwaresuite.html
//
type CfnSimulationApplicationPropsMixin_RobotSoftwareSuiteProperty struct {
	// The name of the robot software suite.
	//
	// `General` is the only supported value.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-robomaker-simulationapplication-robotsoftwaresuite.html#cfn-robomaker-simulationapplication-robotsoftwaresuite-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The version of the robot software suite.
	//
	// Not applicable for General software suite.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-robomaker-simulationapplication-robotsoftwaresuite.html#cfn-robomaker-simulationapplication-robotsoftwaresuite-version
	//
	Version *string `field:"optional" json:"version" yaml:"version"`
}

