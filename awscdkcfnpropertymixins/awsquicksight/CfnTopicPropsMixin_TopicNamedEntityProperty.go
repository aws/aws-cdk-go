package awsquicksight


// A structure that represents a named entity.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const topicNamedEntityProperty: quicksight.CfnTopicPropsMixin.TopicNamedEntityProperty = {
//     definition: [{
//       fieldName: 'fieldName',
//       metric: {
//         aggregation: 'aggregation',
//         aggregationFunctionParameters: {
//           aggregationFunctionParametersKey: 'aggregationFunctionParameters',
//         },
//       },
//       propertyName: 'propertyName',
//       propertyRole: 'propertyRole',
//       propertyUsage: 'propertyUsage',
//     }],
//     entityDescription: 'entityDescription',
//     entityName: 'entityName',
//     entitySynonyms: ['entitySynonyms'],
//     semanticEntityType: {
//       subTypeName: 'subTypeName',
//       typeName: 'typeName',
//       typeParameters: {
//         typeParametersKey: 'typeParameters',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-topicnamedentity.html
//
type CfnTopicPropsMixin_TopicNamedEntityProperty struct {
	// The definition of a named entity.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-topicnamedentity.html#cfn-quicksight-topic-topicnamedentity-definition
	//
	Definition interface{} `field:"optional" json:"definition" yaml:"definition"`
	// The description of the named entity.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-topicnamedentity.html#cfn-quicksight-topic-topicnamedentity-entitydescription
	//
	EntityDescription *string `field:"optional" json:"entityDescription" yaml:"entityDescription"`
	// The name of the named entity.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-topicnamedentity.html#cfn-quicksight-topic-topicnamedentity-entityname
	//
	EntityName *string `field:"optional" json:"entityName" yaml:"entityName"`
	// The other names or aliases for the named entity.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-topicnamedentity.html#cfn-quicksight-topic-topicnamedentity-entitysynonyms
	//
	EntitySynonyms *[]*string `field:"optional" json:"entitySynonyms" yaml:"entitySynonyms"`
	// The type of named entity that a topic represents.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-topicnamedentity.html#cfn-quicksight-topic-topicnamedentity-semanticentitytype
	//
	SemanticEntityType interface{} `field:"optional" json:"semanticEntityType" yaml:"semanticEntityType"`
}

