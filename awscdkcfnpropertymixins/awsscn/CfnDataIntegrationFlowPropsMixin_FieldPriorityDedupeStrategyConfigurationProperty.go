package awsscn


// The field priority deduplication strategy configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_scn as scn } from '@aws-cdk/cfn-property-mixins';
//   const fieldPriorityDedupeStrategyConfigurationProperty: scn.CfnDataIntegrationFlowPropsMixin.FieldPriorityDedupeStrategyConfigurationProperty = {
//     fields: [{
//       name: 'name',
//       sortOrder: 'sortOrder',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-fieldprioritydedupestrategyconfiguration.html
//
type CfnDataIntegrationFlowPropsMixin_FieldPriorityDedupeStrategyConfigurationProperty struct {
	// The list of field names and their sort order for deduplication.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-fieldprioritydedupestrategyconfiguration.html#cfn-scn-dataintegrationflow-fieldprioritydedupestrategyconfiguration-fields
	//
	Fields interface{} `field:"optional" json:"fields" yaml:"fields"`
}

