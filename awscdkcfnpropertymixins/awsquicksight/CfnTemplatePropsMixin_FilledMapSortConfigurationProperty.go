package awsquicksight


// The sort configuration of a `FilledMapVisual` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const filledMapSortConfigurationProperty: quicksight.CfnTemplatePropsMixin.FilledMapSortConfigurationProperty = {
//     categorySort: [{
//       columnSort: {
//         aggregationFunction: {
//           attributeAggregationFunction: {
//             simpleAttributeAggregation: 'simpleAttributeAggregation',
//             valueForMultipleValues: 'valueForMultipleValues',
//           },
//           categoricalAggregationFunction: 'categoricalAggregationFunction',
//           dateAggregationFunction: 'dateAggregationFunction',
//           numericalAggregationFunction: {
//             percentileAggregation: {
//               percentileValue: 123,
//             },
//             simpleNumericalAggregation: 'simpleNumericalAggregation',
//           },
//         },
//         direction: 'direction',
//         sortBy: {
//           columnName: 'columnName',
//           dataSetIdentifier: 'dataSetIdentifier',
//           topicIdentifier: 'topicIdentifier',
//         },
//       },
//       fieldSort: {
//         direction: 'direction',
//         fieldId: 'fieldId',
//       },
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-filledmapsortconfiguration.html
//
type CfnTemplatePropsMixin_FilledMapSortConfigurationProperty struct {
	// The sort configuration of the location fields.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-filledmapsortconfiguration.html#cfn-quicksight-template-filledmapsortconfiguration-categorysort
	//
	CategorySort interface{} `field:"optional" json:"categorySort" yaml:"categorySort"`
}

