package awsquicksight


// Allows data paths to be sorted by a specific data value.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const dataPathSortProperty: quicksight.CfnDashboardPropsMixin.DataPathSortProperty = {
//     direction: 'direction',
//     sortPaths: [{
//       dataPathType: {
//         pivotTableDataPathType: 'pivotTableDataPathType',
//       },
//       fieldId: 'fieldId',
//       fieldValue: 'fieldValue',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-datapathsort.html
//
type CfnDashboardPropsMixin_DataPathSortProperty struct {
	// Determines the sort direction.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-datapathsort.html#cfn-quicksight-dashboard-datapathsort-direction
	//
	Direction *string `field:"optional" json:"direction" yaml:"direction"`
	// The list of data paths that need to be sorted.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-datapathsort.html#cfn-quicksight-dashboard-datapathsort-sortpaths
	//
	SortPaths interface{} `field:"optional" json:"sortPaths" yaml:"sortPaths"`
}

