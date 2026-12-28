package awsquicksight


// Determines the border options for a table visual.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const globalTableBorderOptionsProperty: quicksight.CfnDashboardPropsMixin.GlobalTableBorderOptionsProperty = {
//     sideSpecificBorder: {
//       bottom: {
//         color: 'color',
//         style: 'style',
//         thickness: 123,
//       },
//       innerHorizontal: {
//         color: 'color',
//         style: 'style',
//         thickness: 123,
//       },
//       innerVertical: {
//         color: 'color',
//         style: 'style',
//         thickness: 123,
//       },
//       left: {
//         color: 'color',
//         style: 'style',
//         thickness: 123,
//       },
//       right: {
//         color: 'color',
//         style: 'style',
//         thickness: 123,
//       },
//       top: {
//         color: 'color',
//         style: 'style',
//         thickness: 123,
//       },
//     },
//     uniformBorder: {
//       color: 'color',
//       style: 'style',
//       thickness: 123,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-globaltableborderoptions.html
//
type CfnDashboardPropsMixin_GlobalTableBorderOptionsProperty struct {
	// Determines the options for side specific border.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-globaltableborderoptions.html#cfn-quicksight-dashboard-globaltableborderoptions-sidespecificborder
	//
	SideSpecificBorder interface{} `field:"optional" json:"sideSpecificBorder" yaml:"sideSpecificBorder"`
	// Determines the options for uniform border.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-globaltableborderoptions.html#cfn-quicksight-dashboard-globaltableborderoptions-uniformborder
	//
	UniformBorder interface{} `field:"optional" json:"uniformBorder" yaml:"uniformBorder"`
}

