package awsquicksight


// A visual that contains custom content.
//
// For more information, see [Using custom visual content](https://docs.aws.amazon.com/quicksight/latest/user/custom-visual-content.html) in the *Amazon Quick Suite User Guide* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const customContentVisualProperty: quicksight.CfnDashboardPropsMixin.CustomContentVisualProperty = {
//     actions: [{
//       actionOperations: [{
//         filterOperation: {
//           selectedFieldsConfiguration: {
//             selectedColumns: [{
//               columnName: 'columnName',
//               dataSetIdentifier: 'dataSetIdentifier',
//               topicIdentifier: 'topicIdentifier',
//             }],
//             selectedFieldOptions: 'selectedFieldOptions',
//             selectedFields: ['selectedFields'],
//           },
//           targetVisualsConfiguration: {
//             sameSheetTargetVisualConfiguration: {
//               targetVisualOptions: 'targetVisualOptions',
//               targetVisuals: ['targetVisuals'],
//             },
//           },
//         },
//         navigationOperation: {
//           localNavigationConfiguration: {
//             targetSheetId: 'targetSheetId',
//           },
//         },
//         setParametersOperation: {
//           parameterValueConfigurations: [{
//             destinationParameterName: 'destinationParameterName',
//             value: {
//               customValuesConfiguration: {
//                 customValues: {
//                   dateTimeValues: ['dateTimeValues'],
//                   decimalValues: [123],
//                   integerValues: [123],
//                   stringValues: ['stringValues'],
//                 },
//                 includeNullValue: false,
//               },
//               selectAllValueOptions: 'selectAllValueOptions',
//               sourceColumn: {
//                 columnName: 'columnName',
//                 dataSetIdentifier: 'dataSetIdentifier',
//                 topicIdentifier: 'topicIdentifier',
//               },
//               sourceField: 'sourceField',
//               sourceParameterName: 'sourceParameterName',
//             },
//           }],
//         },
//         urlOperation: {
//           urlTarget: 'urlTarget',
//           urlTemplate: 'urlTemplate',
//         },
//       }],
//       customActionId: 'customActionId',
//       name: 'name',
//       status: 'status',
//       trigger: 'trigger',
//     }],
//     chartConfiguration: {
//       contentType: 'contentType',
//       contentUrl: 'contentUrl',
//       imageScaling: 'imageScaling',
//       interactions: {
//         contextMenuOption: {
//           availabilityStatus: 'availabilityStatus',
//         },
//         visualMenuOption: {
//           availabilityStatus: 'availabilityStatus',
//         },
//       },
//     },
//     dataSetIdentifier: 'dataSetIdentifier',
//     subtitle: {
//       formatText: {
//         plainText: 'plainText',
//         richText: 'richText',
//       },
//       visibility: 'visibility',
//     },
//     title: {
//       formatText: {
//         plainText: 'plainText',
//         richText: 'richText',
//       },
//       visibility: 'visibility',
//     },
//     topicIdentifier: 'topicIdentifier',
//     visualContentAltText: 'visualContentAltText',
//     visualId: 'visualId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-customcontentvisual.html
//
type CfnDashboardPropsMixin_CustomContentVisualProperty struct {
	// The list of custom actions that are configured for a visual.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-customcontentvisual.html#cfn-quicksight-dashboard-customcontentvisual-actions
	//
	Actions interface{} `field:"optional" json:"actions" yaml:"actions"`
	// The configuration of a `CustomContentVisual` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-customcontentvisual.html#cfn-quicksight-dashboard-customcontentvisual-chartconfiguration
	//
	ChartConfiguration interface{} `field:"optional" json:"chartConfiguration" yaml:"chartConfiguration"`
	// The dataset that is used to create the custom content visual.
	//
	// You can't create a visual without a dataset.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-customcontentvisual.html#cfn-quicksight-dashboard-customcontentvisual-datasetidentifier
	//
	// Default: - "".
	//
	DataSetIdentifier *string `field:"optional" json:"dataSetIdentifier" yaml:"dataSetIdentifier"`
	// The subtitle that is displayed on the visual.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-customcontentvisual.html#cfn-quicksight-dashboard-customcontentvisual-subtitle
	//
	Subtitle interface{} `field:"optional" json:"subtitle" yaml:"subtitle"`
	// The title that is displayed on the visual.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-customcontentvisual.html#cfn-quicksight-dashboard-customcontentvisual-title
	//
	Title interface{} `field:"optional" json:"title" yaml:"title"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-customcontentvisual.html#cfn-quicksight-dashboard-customcontentvisual-topicidentifier
	//
	TopicIdentifier *string `field:"optional" json:"topicIdentifier" yaml:"topicIdentifier"`
	// The alt text for the visual.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-customcontentvisual.html#cfn-quicksight-dashboard-customcontentvisual-visualcontentalttext
	//
	VisualContentAltText *string `field:"optional" json:"visualContentAltText" yaml:"visualContentAltText"`
	// The unique identifier of a visual.
	//
	// This identifier must be unique within the context of a dashboard, template, or analysis. Two dashboards, analyses, or templates can have visuals with the same identifiers.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-customcontentvisual.html#cfn-quicksight-dashboard-customcontentvisual-visualid
	//
	VisualId *string `field:"optional" json:"visualId" yaml:"visualId"`
}

