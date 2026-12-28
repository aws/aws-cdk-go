package awsscn


// A deduplication field.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_scn as scn } from '@aws-cdk/cfn-property-mixins';
//   const fieldPriorityDedupeFieldProperty: scn.CfnDataIntegrationFlowPropsMixin.FieldPriorityDedupeFieldProperty = {
//     name: 'name',
//     sortOrder: 'sortOrder',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-fieldprioritydedupefield.html
//
type CfnDataIntegrationFlowPropsMixin_FieldPriorityDedupeFieldProperty struct {
	// The name of the deduplication field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-fieldprioritydedupefield.html#cfn-scn-dataintegrationflow-fieldprioritydedupefield-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The sort order.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-fieldprioritydedupefield.html#cfn-scn-dataintegrationflow-fieldprioritydedupefield-sortorder
	//
	SortOrder *string `field:"optional" json:"sortOrder" yaml:"sortOrder"`
}

