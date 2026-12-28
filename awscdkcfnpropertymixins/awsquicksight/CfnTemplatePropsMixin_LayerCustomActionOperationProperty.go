package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const layerCustomActionOperationProperty: quicksight.CfnTemplatePropsMixin.LayerCustomActionOperationProperty = {
//     filterOperation: {
//       selectedFieldsConfiguration: {
//         selectedColumns: [{
//           columnName: 'columnName',
//           dataSetIdentifier: 'dataSetIdentifier',
//           topicIdentifier: 'topicIdentifier',
//         }],
//         selectedFieldOptions: 'selectedFieldOptions',
//         selectedFields: ['selectedFields'],
//       },
//       targetVisualsConfiguration: {
//         sameSheetTargetVisualConfiguration: {
//           targetVisualOptions: 'targetVisualOptions',
//           targetVisuals: ['targetVisuals'],
//         },
//       },
//     },
//     navigationOperation: {
//       localNavigationConfiguration: {
//         targetSheetId: 'targetSheetId',
//       },
//     },
//     setParametersOperation: {
//       parameterValueConfigurations: [{
//         destinationParameterName: 'destinationParameterName',
//         value: {
//           customValuesConfiguration: {
//             customValues: {
//               dateTimeValues: ['dateTimeValues'],
//               decimalValues: [123],
//               integerValues: [123],
//               stringValues: ['stringValues'],
//             },
//             includeNullValue: false,
//           },
//           selectAllValueOptions: 'selectAllValueOptions',
//           sourceColumn: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           sourceField: 'sourceField',
//           sourceParameterName: 'sourceParameterName',
//         },
//       }],
//     },
//     urlOperation: {
//       urlTarget: 'urlTarget',
//       urlTemplate: 'urlTemplate',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-layercustomactionoperation.html
//
type CfnTemplatePropsMixin_LayerCustomActionOperationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-layercustomactionoperation.html#cfn-quicksight-template-layercustomactionoperation-filteroperation
	//
	FilterOperation interface{} `field:"optional" json:"filterOperation" yaml:"filterOperation"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-layercustomactionoperation.html#cfn-quicksight-template-layercustomactionoperation-navigationoperation
	//
	NavigationOperation interface{} `field:"optional" json:"navigationOperation" yaml:"navigationOperation"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-layercustomactionoperation.html#cfn-quicksight-template-layercustomactionoperation-setparametersoperation
	//
	SetParametersOperation interface{} `field:"optional" json:"setParametersOperation" yaml:"setParametersOperation"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-layercustomactionoperation.html#cfn-quicksight-template-layercustomactionoperation-urloperation
	//
	UrlOperation interface{} `field:"optional" json:"urlOperation" yaml:"urlOperation"`
}

