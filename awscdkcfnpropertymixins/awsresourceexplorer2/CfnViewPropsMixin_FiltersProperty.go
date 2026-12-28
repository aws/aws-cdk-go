package awsresourceexplorer2


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_resourceexplorer2 as resourceexplorer2 } from '@aws-cdk/cfn-property-mixins';
//   const filtersProperty: resourceexplorer2.CfnViewPropsMixin.FiltersProperty = {
//     filterString: 'filterString',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resourceexplorer2-view-filters.html
//
type CfnViewPropsMixin_FiltersProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resourceexplorer2-view-filters.html#cfn-resourceexplorer2-view-filters-filterstring
	//
	FilterString *string `field:"optional" json:"filterString" yaml:"filterString"`
}

