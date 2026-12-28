package awsquicksight


// The options that determine the default settings for a grid layout configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const defaultGridLayoutConfigurationProperty: quicksight.CfnDashboardPropsMixin.DefaultGridLayoutConfigurationProperty = {
//     canvasSizeOptions: {
//       screenCanvasSizeOptions: {
//         optimizedViewPortWidth: 'optimizedViewPortWidth',
//         resizeOption: 'resizeOption',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultgridlayoutconfiguration.html
//
type CfnDashboardPropsMixin_DefaultGridLayoutConfigurationProperty struct {
	// Determines the screen canvas size options for a grid layout.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultgridlayoutconfiguration.html#cfn-quicksight-dashboard-defaultgridlayoutconfiguration-canvassizeoptions
	//
	CanvasSizeOptions interface{} `field:"optional" json:"canvasSizeOptions" yaml:"canvasSizeOptions"`
}

