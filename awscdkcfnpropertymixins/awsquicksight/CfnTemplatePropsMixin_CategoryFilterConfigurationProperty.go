package awsquicksight


// The configuration for a `CategoryFilter` .
//
// This is a union type structure. For this structure to be valid, only one of the attributes can be defined.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const categoryFilterConfigurationProperty: quicksight.CfnTemplatePropsMixin.CategoryFilterConfigurationProperty = {
//     customFilterConfiguration: {
//       categoryValue: 'categoryValue',
//       matchOperator: 'matchOperator',
//       nullOption: 'nullOption',
//       parameterName: 'parameterName',
//       selectAllOptions: 'selectAllOptions',
//     },
//     customFilterListConfiguration: {
//       categoryValues: ['categoryValues'],
//       matchOperator: 'matchOperator',
//       nullOption: 'nullOption',
//       selectAllOptions: 'selectAllOptions',
//     },
//     filterListConfiguration: {
//       categoryValues: ['categoryValues'],
//       matchOperator: 'matchOperator',
//       nullOption: 'nullOption',
//       selectAllOptions: 'selectAllOptions',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-categoryfilterconfiguration.html
//
type CfnTemplatePropsMixin_CategoryFilterConfigurationProperty struct {
	// A custom filter that filters based on a single value.
	//
	// This filter can be partially matched.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-categoryfilterconfiguration.html#cfn-quicksight-template-categoryfilterconfiguration-customfilterconfiguration
	//
	CustomFilterConfiguration interface{} `field:"optional" json:"customFilterConfiguration" yaml:"customFilterConfiguration"`
	// A list of custom filter values.
	//
	// In the Quick Sight console, this filter type is called a custom filter list.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-categoryfilterconfiguration.html#cfn-quicksight-template-categoryfilterconfiguration-customfilterlistconfiguration
	//
	CustomFilterListConfiguration interface{} `field:"optional" json:"customFilterListConfiguration" yaml:"customFilterListConfiguration"`
	// A list of filter configurations.
	//
	// In the Quick Sight console, this filter type is called a filter list.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-categoryfilterconfiguration.html#cfn-quicksight-template-categoryfilterconfiguration-filterlistconfiguration
	//
	FilterListConfiguration interface{} `field:"optional" json:"filterListConfiguration" yaml:"filterListConfiguration"`
}

