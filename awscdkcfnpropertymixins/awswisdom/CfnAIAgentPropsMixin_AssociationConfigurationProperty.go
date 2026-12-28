package awswisdom


// The configuration for an Amazon Q in Connect Assistant Association.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const associationConfigurationProperty: wisdom.CfnAIAgentPropsMixin.AssociationConfigurationProperty = {
//     associationConfigurationData: {
//       knowledgeBaseAssociationConfigurationData: {
//         contentTagFilter: {
//           andConditions: [{
//             key: 'key',
//             value: 'value',
//           }],
//           orConditions: [{
//             andConditions: [{
//               key: 'key',
//               value: 'value',
//             }],
//             tagCondition: {
//               key: 'key',
//               value: 'value',
//             },
//           }],
//           tagCondition: {
//             key: 'key',
//             value: 'value',
//           },
//         },
//         maxResults: 123,
//         overrideKnowledgeBaseSearchType: 'overrideKnowledgeBaseSearchType',
//       },
//     },
//     associationId: 'associationId',
//     associationType: 'associationType',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-associationconfiguration.html
//
type CfnAIAgentPropsMixin_AssociationConfigurationProperty struct {
	// A typed union of the data of the configuration for an Amazon Q in Connect Assistant Association.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-associationconfiguration.html#cfn-wisdom-aiagent-associationconfiguration-associationconfigurationdata
	//
	AssociationConfigurationData interface{} `field:"optional" json:"associationConfigurationData" yaml:"associationConfigurationData"`
	// The identifier of the association for this Association Configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-associationconfiguration.html#cfn-wisdom-aiagent-associationconfiguration-associationid
	//
	AssociationId *string `field:"optional" json:"associationId" yaml:"associationId"`
	// The type of the association for this Association Configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-associationconfiguration.html#cfn-wisdom-aiagent-associationconfiguration-associationtype
	//
	AssociationType *string `field:"optional" json:"associationType" yaml:"associationType"`
}

