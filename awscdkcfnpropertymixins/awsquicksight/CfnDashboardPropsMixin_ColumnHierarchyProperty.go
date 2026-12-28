package awsquicksight


// The option that determines the hierarchy of the fields for a visual element.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const columnHierarchyProperty: quicksight.CfnDashboardPropsMixin.ColumnHierarchyProperty = {
//     dateTimeHierarchy: {
//       drillDownFilters: [{
//         categoryFilter: {
//           categoryValues: ['categoryValues'],
//           column: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//         },
//         numericEqualityFilter: {
//           column: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           value: 123,
//         },
//         timeRangeFilter: {
//           column: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           rangeMaximum: 'rangeMaximum',
//           rangeMinimum: 'rangeMinimum',
//           timeGranularity: 'timeGranularity',
//         },
//       }],
//       hierarchyId: 'hierarchyId',
//     },
//     explicitHierarchy: {
//       columns: [{
//         columnName: 'columnName',
//         dataSetIdentifier: 'dataSetIdentifier',
//         topicIdentifier: 'topicIdentifier',
//       }],
//       drillDownFilters: [{
//         categoryFilter: {
//           categoryValues: ['categoryValues'],
//           column: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//         },
//         numericEqualityFilter: {
//           column: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           value: 123,
//         },
//         timeRangeFilter: {
//           column: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           rangeMaximum: 'rangeMaximum',
//           rangeMinimum: 'rangeMinimum',
//           timeGranularity: 'timeGranularity',
//         },
//       }],
//       hierarchyId: 'hierarchyId',
//     },
//     predefinedHierarchy: {
//       columns: [{
//         columnName: 'columnName',
//         dataSetIdentifier: 'dataSetIdentifier',
//         topicIdentifier: 'topicIdentifier',
//       }],
//       drillDownFilters: [{
//         categoryFilter: {
//           categoryValues: ['categoryValues'],
//           column: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//         },
//         numericEqualityFilter: {
//           column: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           value: 123,
//         },
//         timeRangeFilter: {
//           column: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           rangeMaximum: 'rangeMaximum',
//           rangeMinimum: 'rangeMinimum',
//           timeGranularity: 'timeGranularity',
//         },
//       }],
//       hierarchyId: 'hierarchyId',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-columnhierarchy.html
//
type CfnDashboardPropsMixin_ColumnHierarchyProperty struct {
	// The option that determines the hierarchy of any `DateTime` fields.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-columnhierarchy.html#cfn-quicksight-dashboard-columnhierarchy-datetimehierarchy
	//
	DateTimeHierarchy interface{} `field:"optional" json:"dateTimeHierarchy" yaml:"dateTimeHierarchy"`
	// The option that determines the hierarchy of the fields that are built within a visual's field wells.
	//
	// These fields can't be duplicated to other visuals.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-columnhierarchy.html#cfn-quicksight-dashboard-columnhierarchy-explicithierarchy
	//
	ExplicitHierarchy interface{} `field:"optional" json:"explicitHierarchy" yaml:"explicitHierarchy"`
	// The option that determines the hierarchy of the fields that are defined during data preparation.
	//
	// These fields are available to use in any analysis that uses the data source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-columnhierarchy.html#cfn-quicksight-dashboard-columnhierarchy-predefinedhierarchy
	//
	PredefinedHierarchy interface{} `field:"optional" json:"predefinedHierarchy" yaml:"predefinedHierarchy"`
}

