package awsquicksight


// The options for the canvas of a section-based layout.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const sectionBasedLayoutCanvasSizeOptionsProperty: quicksight.CfnDashboardPropsMixin.SectionBasedLayoutCanvasSizeOptionsProperty = {
//     paperCanvasSizeOptions: {
//       paperMargin: {
//         bottom: 'bottom',
//         left: 'left',
//         right: 'right',
//         top: 'top',
//       },
//       paperOrientation: 'paperOrientation',
//       paperSize: 'paperSize',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-sectionbasedlayoutcanvassizeoptions.html
//
type CfnDashboardPropsMixin_SectionBasedLayoutCanvasSizeOptionsProperty struct {
	// The options for a paper canvas of a section-based layout.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-sectionbasedlayoutcanvassizeoptions.html#cfn-quicksight-dashboard-sectionbasedlayoutcanvassizeoptions-papercanvassizeoptions
	//
	PaperCanvasSizeOptions interface{} `field:"optional" json:"paperCanvasSizeOptions" yaml:"paperCanvasSizeOptions"`
}

