package awsquicksight


// The configuration for a grid layout. Also called a tiled layout.
//
// Visuals snap to a grid with standard spacing and alignment. Dashboards are displayed as designed, with options to fit to screen or view at actual size.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const gridLayoutConfigurationProperty: quicksight.CfnDashboardPropsMixin.GridLayoutConfigurationProperty = {
//     canvasSizeOptions: {
//       screenCanvasSizeOptions: {
//         optimizedViewPortWidth: 'optimizedViewPortWidth',
//         resizeOption: 'resizeOption',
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
//       columnIndex: 123,
//       columnSpan: 123,
//       elementId: 'elementId',
//       elementType: 'elementType',
//       loadingAnimation: {
//         visibility: 'visibility',
//       },
//       padding: 'padding',
//       rowIndex: 123,
//       rowSpan: 123,
//       selectedBorderStyle: {
//         color: 'color',
//         visibility: 'visibility',
//         width: 'width',
//       },
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-gridlayoutconfiguration.html
//
type CfnDashboardPropsMixin_GridLayoutConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-gridlayoutconfiguration.html#cfn-quicksight-dashboard-gridlayoutconfiguration-canvassizeoptions
	//
	CanvasSizeOptions interface{} `field:"optional" json:"canvasSizeOptions" yaml:"canvasSizeOptions"`
	// The elements that are included in a grid layout.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-gridlayoutconfiguration.html#cfn-quicksight-dashboard-gridlayoutconfiguration-elements
	//
	Elements interface{} `field:"optional" json:"elements" yaml:"elements"`
}

