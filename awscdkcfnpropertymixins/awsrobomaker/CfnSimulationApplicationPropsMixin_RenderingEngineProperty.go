package awsrobomaker


// Information about a rendering engine.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_robomaker as robomaker } from '@aws-cdk/cfn-property-mixins';
//   const renderingEngineProperty: robomaker.CfnSimulationApplicationPropsMixin.RenderingEngineProperty = {
//     name: 'name',
//     version: 'version',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-robomaker-simulationapplication-renderingengine.html
//
type CfnSimulationApplicationPropsMixin_RenderingEngineProperty struct {
	// The name of the rendering engine.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-robomaker-simulationapplication-renderingengine.html#cfn-robomaker-simulationapplication-renderingengine-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The version of the rendering engine.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-robomaker-simulationapplication-renderingengine.html#cfn-robomaker-simulationapplication-renderingengine-version
	//
	Version *string `field:"optional" json:"version" yaml:"version"`
}

