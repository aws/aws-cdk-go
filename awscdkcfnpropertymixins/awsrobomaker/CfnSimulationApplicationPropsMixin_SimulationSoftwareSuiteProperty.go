package awsrobomaker


// Information about a simulation software suite.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_robomaker as robomaker } from '@aws-cdk/cfn-property-mixins';
//   const simulationSoftwareSuiteProperty: robomaker.CfnSimulationApplicationPropsMixin.SimulationSoftwareSuiteProperty = {
//     name: 'name',
//     version: 'version',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-robomaker-simulationapplication-simulationsoftwaresuite.html
//
type CfnSimulationApplicationPropsMixin_SimulationSoftwareSuiteProperty struct {
	// The name of the simulation software suite.
	//
	// `SimulationRuntime` is the only supported value.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-robomaker-simulationapplication-simulationsoftwaresuite.html#cfn-robomaker-simulationapplication-simulationsoftwaresuite-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The version of the simulation software suite.
	//
	// Not applicable for `SimulationRuntime` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-robomaker-simulationapplication-simulationsoftwaresuite.html#cfn-robomaker-simulationapplication-simulationsoftwaresuite-version
	//
	Version *string `field:"optional" json:"version" yaml:"version"`
}

