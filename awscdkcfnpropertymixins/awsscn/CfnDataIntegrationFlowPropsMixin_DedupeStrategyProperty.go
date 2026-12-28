package awsscn


// The deduplication strategy.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_scn as scn } from '@aws-cdk/cfn-property-mixins';
//   const dedupeStrategyProperty: scn.CfnDataIntegrationFlowPropsMixin.DedupeStrategyProperty = {
//     fieldPriority: {
//       fields: [{
//         name: 'name',
//         sortOrder: 'sortOrder',
//       }],
//     },
//     type: 'type',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-dedupestrategy.html
//
type CfnDataIntegrationFlowPropsMixin_DedupeStrategyProperty struct {
	// The field priority deduplication strategy configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-dedupestrategy.html#cfn-scn-dataintegrationflow-dedupestrategy-fieldpriority
	//
	FieldPriority interface{} `field:"optional" json:"fieldPriority" yaml:"fieldPriority"`
	// The deduplication strategy type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-dedupestrategy.html#cfn-scn-dataintegrationflow-dedupestrategy-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
}

