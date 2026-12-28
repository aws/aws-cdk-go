package awsquicksight


// The options that determine the default settings for a paginated layout configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const defaultPaginatedLayoutConfigurationProperty: quicksight.CfnDashboardPropsMixin.DefaultPaginatedLayoutConfigurationProperty = {
//     sectionBased: {
//       canvasSizeOptions: {
//         paperCanvasSizeOptions: {
//           paperMargin: {
//             bottom: 'bottom',
//             left: 'left',
//             right: 'right',
//             top: 'top',
//           },
//           paperOrientation: 'paperOrientation',
//           paperSize: 'paperSize',
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultpaginatedlayoutconfiguration.html
//
type CfnDashboardPropsMixin_DefaultPaginatedLayoutConfigurationProperty struct {
	// The options that determine the default settings for a section-based layout configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultpaginatedlayoutconfiguration.html#cfn-quicksight-dashboard-defaultpaginatedlayoutconfiguration-sectionbased
	//
	SectionBased interface{} `field:"optional" json:"sectionBased" yaml:"sectionBased"`
}

