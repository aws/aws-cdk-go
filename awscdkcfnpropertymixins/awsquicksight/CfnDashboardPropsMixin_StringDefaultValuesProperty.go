package awsquicksight


// The default values of the `StringParameterDeclaration` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const stringDefaultValuesProperty: quicksight.CfnDashboardPropsMixin.StringDefaultValuesProperty = {
//     dynamicValue: {
//       defaultValueColumn: {
//         columnName: 'columnName',
//         dataSetIdentifier: 'dataSetIdentifier',
//         topicIdentifier: 'topicIdentifier',
//       },
//       groupNameColumn: {
//         columnName: 'columnName',
//         dataSetIdentifier: 'dataSetIdentifier',
//         topicIdentifier: 'topicIdentifier',
//       },
//       userNameColumn: {
//         columnName: 'columnName',
//         dataSetIdentifier: 'dataSetIdentifier',
//         topicIdentifier: 'topicIdentifier',
//       },
//     },
//     staticValues: ['staticValues'],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-stringdefaultvalues.html
//
type CfnDashboardPropsMixin_StringDefaultValuesProperty struct {
	// The dynamic value of the `StringDefaultValues` .
	//
	// Different defaults displayed according to users, groups, and values mapping.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-stringdefaultvalues.html#cfn-quicksight-dashboard-stringdefaultvalues-dynamicvalue
	//
	DynamicValue interface{} `field:"optional" json:"dynamicValue" yaml:"dynamicValue"`
	// The static values of the `DecimalDefaultValues` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-stringdefaultvalues.html#cfn-quicksight-dashboard-stringdefaultvalues-staticvalues
	//
	StaticValues *[]*string `field:"optional" json:"staticValues" yaml:"staticValues"`
}

