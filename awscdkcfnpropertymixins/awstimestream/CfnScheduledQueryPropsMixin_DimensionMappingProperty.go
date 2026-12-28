package awstimestream


// This type is used to map column(s) from the query result to a dimension in the destination table.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_timestream as timestream } from '@aws-cdk/cfn-property-mixins';
//   const dimensionMappingProperty: timestream.CfnScheduledQueryPropsMixin.DimensionMappingProperty = {
//     dimensionValueType: 'dimensionValueType',
//     name: 'name',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-timestream-scheduledquery-dimensionmapping.html
//
type CfnScheduledQueryPropsMixin_DimensionMappingProperty struct {
	// Type for the dimension: VARCHAR.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-timestream-scheduledquery-dimensionmapping.html#cfn-timestream-scheduledquery-dimensionmapping-dimensionvaluetype
	//
	DimensionValueType *string `field:"optional" json:"dimensionValueType" yaml:"dimensionValueType"`
	// Column name from query result.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-timestream-scheduledquery-dimensionmapping.html#cfn-timestream-scheduledquery-dimensionmapping-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
}

