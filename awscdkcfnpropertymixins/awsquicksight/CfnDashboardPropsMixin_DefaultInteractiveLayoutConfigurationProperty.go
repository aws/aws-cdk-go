package awsquicksight


// The options that determine the default settings for interactive layout configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const defaultInteractiveLayoutConfigurationProperty: quicksight.CfnDashboardPropsMixin.DefaultInteractiveLayoutConfigurationProperty = {
//     freeForm: {
//       canvasSizeOptions: {
//         screenCanvasSizeOptions: {
//           optimizedViewPortWidth: 'optimizedViewPortWidth',
//         },
//       },
//     },
//     grid: {
//       canvasSizeOptions: {
//         screenCanvasSizeOptions: {
//           optimizedViewPortWidth: 'optimizedViewPortWidth',
//           resizeOption: 'resizeOption',
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultinteractivelayoutconfiguration.html
//
type CfnDashboardPropsMixin_DefaultInteractiveLayoutConfigurationProperty struct {
	// The options that determine the default settings of a free-form layout configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultinteractivelayoutconfiguration.html#cfn-quicksight-dashboard-defaultinteractivelayoutconfiguration-freeform
	//
	FreeForm interface{} `field:"optional" json:"freeForm" yaml:"freeForm"`
	// The options that determine the default settings for a grid layout configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultinteractivelayoutconfiguration.html#cfn-quicksight-dashboard-defaultinteractivelayoutconfiguration-grid
	//
	Grid interface{} `field:"optional" json:"grid" yaml:"grid"`
}

