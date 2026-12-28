package awsquicksight


// The configuration of a free-form layout.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const freeFormLayoutConfigurationProperty: quicksight.CfnDashboardPropsMixin.FreeFormLayoutConfigurationProperty = {
//     canvasSizeOptions: {
//       screenCanvasSizeOptions: {
//         optimizedViewPortWidth: 'optimizedViewPortWidth',
//       },
//     },
//     elements: [{
//       backgroundStyle: {
//         color: 'color',
//         visibility: 'visibility',
//       },
//       borderRadius: 'borderRadius',
//       borderStyle: {
//         color: 'color',
//         visibility: 'visibility',
//         width: 'width',
//       },
//       elementId: 'elementId',
//       elementType: 'elementType',
//       height: 'height',
//       loadingAnimation: {
//         visibility: 'visibility',
//       },
//       padding: 'padding',
//       renderingRules: [{
//         configurationOverrides: {
//           visibility: 'visibility',
//         },
//         expression: 'expression',
//       }],
//       selectedBorderStyle: {
//         color: 'color',
//         visibility: 'visibility',
//         width: 'width',
//       },
//       visibility: 'visibility',
//       width: 'width',
//       xAxisLocation: 'xAxisLocation',
//       yAxisLocation: 'yAxisLocation',
//     }],
//     groups: [{
//       id: 'id',
//       members: [{
//         id: 'id',
//         type: 'type',
//       }],
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-freeformlayoutconfiguration.html
//
type CfnDashboardPropsMixin_FreeFormLayoutConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-freeformlayoutconfiguration.html#cfn-quicksight-dashboard-freeformlayoutconfiguration-canvassizeoptions
	//
	CanvasSizeOptions interface{} `field:"optional" json:"canvasSizeOptions" yaml:"canvasSizeOptions"`
	// The elements that are included in a free-form layout.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-freeformlayoutconfiguration.html#cfn-quicksight-dashboard-freeformlayoutconfiguration-elements
	//
	Elements interface{} `field:"optional" json:"elements" yaml:"elements"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-freeformlayoutconfiguration.html#cfn-quicksight-dashboard-freeformlayoutconfiguration-groups
	//
	Groups interface{} `field:"optional" json:"groups" yaml:"groups"`
}

