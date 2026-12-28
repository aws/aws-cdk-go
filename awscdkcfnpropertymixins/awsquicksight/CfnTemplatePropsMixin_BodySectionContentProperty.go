package awsquicksight


// The configuration of content in a body section.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const bodySectionContentProperty: quicksight.CfnTemplatePropsMixin.BodySectionContentProperty = {
//     layout: {
//       freeFormLayout: {
//         elements: [{
//           backgroundStyle: {
//             color: 'color',
//             visibility: 'visibility',
//           },
//           borderStyle: {
//             color: 'color',
//             visibility: 'visibility',
//           },
//           elementId: 'elementId',
//           elementType: 'elementType',
//           height: 'height',
//           loadingAnimation: {
//             visibility: 'visibility',
//           },
//           renderingRules: [{
//             configurationOverrides: {
//               visibility: 'visibility',
//             },
//             expression: 'expression',
//           }],
//           selectedBorderStyle: {
//             color: 'color',
//             visibility: 'visibility',
//           },
//           visibility: 'visibility',
//           width: 'width',
//           xAxisLocation: 'xAxisLocation',
//           yAxisLocation: 'yAxisLocation',
//         }],
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-bodysectioncontent.html
//
type CfnTemplatePropsMixin_BodySectionContentProperty struct {
	// The layout configuration of a body section.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-bodysectioncontent.html#cfn-quicksight-template-bodysectioncontent-layout
	//
	Layout interface{} `field:"optional" json:"layout" yaml:"layout"`
}

