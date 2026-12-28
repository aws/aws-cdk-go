package awsquicksight

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnTopicPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const cfnTopicMixinProps: quicksight.CfnTopicMixinProps = {
//     awsAccountId: 'awsAccountId',
//     configOptions: {
//       qBusinessInsightsEnabled: false,
//     },
//     customInstructions: {
//       customInstructionsString: 'customInstructionsString',
//     },
//     dataSets: [{
//       calculatedFields: [{
//         aggregation: 'aggregation',
//         allowedAggregations: ['allowedAggregations'],
//         calculatedFieldDescription: 'calculatedFieldDescription',
//         calculatedFieldName: 'calculatedFieldName',
//         calculatedFieldSynonyms: ['calculatedFieldSynonyms'],
//         cellValueSynonyms: [{
//           cellValue: 'cellValue',
//           synonyms: ['synonyms'],
//         }],
//         columnDataRole: 'columnDataRole',
//         comparativeOrder: {
//           specifedOrder: ['specifedOrder'],
//           treatUndefinedSpecifiedValues: 'treatUndefinedSpecifiedValues',
//           useOrdering: 'useOrdering',
//         },
//         defaultFormatting: {
//           displayFormat: 'displayFormat',
//           displayFormatOptions: {
//             blankCellFormat: 'blankCellFormat',
//             currencySymbol: 'currencySymbol',
//             dateFormat: 'dateFormat',
//             decimalSeparator: 'decimalSeparator',
//             fractionDigits: 123,
//             groupingSeparator: 'groupingSeparator',
//             negativeFormat: {
//               prefix: 'prefix',
//               suffix: 'suffix',
//             },
//             prefix: 'prefix',
//             suffix: 'suffix',
//             unitScaler: 'unitScaler',
//             useBlankCellFormat: false,
//             useGrouping: false,
//           },
//         },
//         disableIndexing: false,
//         expression: 'expression',
//         isIncludedInTopic: false,
//         neverAggregateInFilter: false,
//         nonAdditive: false,
//         notAllowedAggregations: ['notAllowedAggregations'],
//         semanticType: {
//           falseyCellValue: 'falseyCellValue',
//           falseyCellValueSynonyms: ['falseyCellValueSynonyms'],
//           subTypeName: 'subTypeName',
//           truthyCellValue: 'truthyCellValue',
//           truthyCellValueSynonyms: ['truthyCellValueSynonyms'],
//           typeName: 'typeName',
//           typeParameters: {
//             typeParametersKey: 'typeParameters',
//           },
//         },
//         timeGranularity: 'timeGranularity',
//       }],
//       columns: [{
//         aggregation: 'aggregation',
//         allowedAggregations: ['allowedAggregations'],
//         cellValueSynonyms: [{
//           cellValue: 'cellValue',
//           synonyms: ['synonyms'],
//         }],
//         columnDataRole: 'columnDataRole',
//         columnDescription: 'columnDescription',
//         columnFriendlyName: 'columnFriendlyName',
//         columnName: 'columnName',
//         columnSynonyms: ['columnSynonyms'],
//         comparativeOrder: {
//           specifedOrder: ['specifedOrder'],
//           treatUndefinedSpecifiedValues: 'treatUndefinedSpecifiedValues',
//           useOrdering: 'useOrdering',
//         },
//         defaultFormatting: {
//           displayFormat: 'displayFormat',
//           displayFormatOptions: {
//             blankCellFormat: 'blankCellFormat',
//             currencySymbol: 'currencySymbol',
//             dateFormat: 'dateFormat',
//             decimalSeparator: 'decimalSeparator',
//             fractionDigits: 123,
//             groupingSeparator: 'groupingSeparator',
//             negativeFormat: {
//               prefix: 'prefix',
//               suffix: 'suffix',
//             },
//             prefix: 'prefix',
//             suffix: 'suffix',
//             unitScaler: 'unitScaler',
//             useBlankCellFormat: false,
//             useGrouping: false,
//           },
//         },
//         disableIndexing: false,
//         isIncludedInTopic: false,
//         neverAggregateInFilter: false,
//         nonAdditive: false,
//         notAllowedAggregations: ['notAllowedAggregations'],
//         semanticType: {
//           falseyCellValue: 'falseyCellValue',
//           falseyCellValueSynonyms: ['falseyCellValueSynonyms'],
//           subTypeName: 'subTypeName',
//           truthyCellValue: 'truthyCellValue',
//           truthyCellValueSynonyms: ['truthyCellValueSynonyms'],
//           typeName: 'typeName',
//           typeParameters: {
//             typeParametersKey: 'typeParameters',
//           },
//         },
//         timeGranularity: 'timeGranularity',
//       }],
//       dataAggregation: {
//         datasetRowDateGranularity: 'datasetRowDateGranularity',
//         defaultDateColumnName: 'defaultDateColumnName',
//       },
//       datasetArn: 'datasetArn',
//       datasetDescription: 'datasetDescription',
//       datasetName: 'datasetName',
//       filters: [{
//         categoryFilter: {
//           categoryFilterFunction: 'categoryFilterFunction',
//           categoryFilterType: 'categoryFilterType',
//           constant: {
//             collectiveConstant: {
//               valueList: ['valueList'],
//             },
//             constantType: 'constantType',
//             singularConstant: 'singularConstant',
//           },
//           inverse: false,
//         },
//         dateRangeFilter: {
//           constant: {
//             constantType: 'constantType',
//             rangeConstant: {
//               maximum: 'maximum',
//               minimum: 'minimum',
//             },
//           },
//           inclusive: false,
//         },
//         filterClass: 'filterClass',
//         filterDescription: 'filterDescription',
//         filterName: 'filterName',
//         filterSynonyms: ['filterSynonyms'],
//         filterType: 'filterType',
//         numericEqualityFilter: {
//           aggregation: 'aggregation',
//           constant: {
//             constantType: 'constantType',
//             singularConstant: 'singularConstant',
//           },
//         },
//         numericRangeFilter: {
//           aggregation: 'aggregation',
//           constant: {
//             constantType: 'constantType',
//             rangeConstant: {
//               maximum: 'maximum',
//               minimum: 'minimum',
//             },
//           },
//           inclusive: false,
//         },
//         operandFieldName: 'operandFieldName',
//         relativeDateFilter: {
//           constant: {
//             constantType: 'constantType',
//             singularConstant: 'singularConstant',
//           },
//           relativeDateFilterFunction: 'relativeDateFilterFunction',
//           timeGranularity: 'timeGranularity',
//         },
//       }],
//       namedEntities: [{
//         definition: [{
//           fieldName: 'fieldName',
//           metric: {
//             aggregation: 'aggregation',
//             aggregationFunctionParameters: {
//               aggregationFunctionParametersKey: 'aggregationFunctionParameters',
//             },
//           },
//           propertyName: 'propertyName',
//           propertyRole: 'propertyRole',
//           propertyUsage: 'propertyUsage',
//         }],
//         entityDescription: 'entityDescription',
//         entityName: 'entityName',
//         entitySynonyms: ['entitySynonyms'],
//         semanticEntityType: {
//           subTypeName: 'subTypeName',
//           typeName: 'typeName',
//           typeParameters: {
//             typeParametersKey: 'typeParameters',
//           },
//         },
//       }],
//     }],
//     description: 'description',
//     folderArns: ['folderArns'],
//     name: 'name',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     topicId: 'topicId',
//     userExperienceVersion: 'userExperienceVersion',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-topic.html
//
type CfnTopicMixinProps struct {
	// The ID of the AWS account that you want to create a topic in.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-topic.html#cfn-quicksight-topic-awsaccountid
	//
	AwsAccountId *string `field:"optional" json:"awsAccountId" yaml:"awsAccountId"`
	// Configuration options for a `Topic` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-topic.html#cfn-quicksight-topic-configoptions
	//
	ConfigOptions interface{} `field:"optional" json:"configOptions" yaml:"configOptions"`
	// <p>Instructions that provide additional guidance and context for response generation.</p>.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-topic.html#cfn-quicksight-topic-custominstructions
	//
	CustomInstructions interface{} `field:"optional" json:"customInstructions" yaml:"customInstructions"`
	// The data sets that the topic is associated with.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-topic.html#cfn-quicksight-topic-datasets
	//
	DataSets interface{} `field:"optional" json:"dataSets" yaml:"dataSets"`
	// The description of the topic.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-topic.html#cfn-quicksight-topic-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-topic.html#cfn-quicksight-topic-folderarns
	//
	FolderArns *[]*string `field:"optional" json:"folderArns" yaml:"folderArns"`
	// The name of the topic.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-topic.html#cfn-quicksight-topic-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-topic.html#cfn-quicksight-topic-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The ID for the topic.
	//
	// This ID is unique per AWS Region for each AWS account.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-topic.html#cfn-quicksight-topic-topicid
	//
	TopicId *string `field:"optional" json:"topicId" yaml:"topicId"`
	// The user experience version of the topic.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-topic.html#cfn-quicksight-topic-userexperienceversion
	//
	UserExperienceVersion *string `field:"optional" json:"userExperienceVersion" yaml:"userExperienceVersion"`
}

