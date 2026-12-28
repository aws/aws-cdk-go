package awsquicksight


// A structure that represents a dataset.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const datasetMetadataProperty: quicksight.CfnTopicPropsMixin.DatasetMetadataProperty = {
//     calculatedFields: [{
//       aggregation: 'aggregation',
//       allowedAggregations: ['allowedAggregations'],
//       calculatedFieldDescription: 'calculatedFieldDescription',
//       calculatedFieldName: 'calculatedFieldName',
//       calculatedFieldSynonyms: ['calculatedFieldSynonyms'],
//       cellValueSynonyms: [{
//         cellValue: 'cellValue',
//         synonyms: ['synonyms'],
//       }],
//       columnDataRole: 'columnDataRole',
//       comparativeOrder: {
//         specifedOrder: ['specifedOrder'],
//         treatUndefinedSpecifiedValues: 'treatUndefinedSpecifiedValues',
//         useOrdering: 'useOrdering',
//       },
//       defaultFormatting: {
//         displayFormat: 'displayFormat',
//         displayFormatOptions: {
//           blankCellFormat: 'blankCellFormat',
//           currencySymbol: 'currencySymbol',
//           dateFormat: 'dateFormat',
//           decimalSeparator: 'decimalSeparator',
//           fractionDigits: 123,
//           groupingSeparator: 'groupingSeparator',
//           negativeFormat: {
//             prefix: 'prefix',
//             suffix: 'suffix',
//           },
//           prefix: 'prefix',
//           suffix: 'suffix',
//           unitScaler: 'unitScaler',
//           useBlankCellFormat: false,
//           useGrouping: false,
//         },
//       },
//       disableIndexing: false,
//       expression: 'expression',
//       isIncludedInTopic: false,
//       neverAggregateInFilter: false,
//       nonAdditive: false,
//       notAllowedAggregations: ['notAllowedAggregations'],
//       semanticType: {
//         falseyCellValue: 'falseyCellValue',
//         falseyCellValueSynonyms: ['falseyCellValueSynonyms'],
//         subTypeName: 'subTypeName',
//         truthyCellValue: 'truthyCellValue',
//         truthyCellValueSynonyms: ['truthyCellValueSynonyms'],
//         typeName: 'typeName',
//         typeParameters: {
//           typeParametersKey: 'typeParameters',
//         },
//       },
//       timeGranularity: 'timeGranularity',
//     }],
//     columns: [{
//       aggregation: 'aggregation',
//       allowedAggregations: ['allowedAggregations'],
//       cellValueSynonyms: [{
//         cellValue: 'cellValue',
//         synonyms: ['synonyms'],
//       }],
//       columnDataRole: 'columnDataRole',
//       columnDescription: 'columnDescription',
//       columnFriendlyName: 'columnFriendlyName',
//       columnName: 'columnName',
//       columnSynonyms: ['columnSynonyms'],
//       comparativeOrder: {
//         specifedOrder: ['specifedOrder'],
//         treatUndefinedSpecifiedValues: 'treatUndefinedSpecifiedValues',
//         useOrdering: 'useOrdering',
//       },
//       defaultFormatting: {
//         displayFormat: 'displayFormat',
//         displayFormatOptions: {
//           blankCellFormat: 'blankCellFormat',
//           currencySymbol: 'currencySymbol',
//           dateFormat: 'dateFormat',
//           decimalSeparator: 'decimalSeparator',
//           fractionDigits: 123,
//           groupingSeparator: 'groupingSeparator',
//           negativeFormat: {
//             prefix: 'prefix',
//             suffix: 'suffix',
//           },
//           prefix: 'prefix',
//           suffix: 'suffix',
//           unitScaler: 'unitScaler',
//           useBlankCellFormat: false,
//           useGrouping: false,
//         },
//       },
//       disableIndexing: false,
//       isIncludedInTopic: false,
//       neverAggregateInFilter: false,
//       nonAdditive: false,
//       notAllowedAggregations: ['notAllowedAggregations'],
//       semanticType: {
//         falseyCellValue: 'falseyCellValue',
//         falseyCellValueSynonyms: ['falseyCellValueSynonyms'],
//         subTypeName: 'subTypeName',
//         truthyCellValue: 'truthyCellValue',
//         truthyCellValueSynonyms: ['truthyCellValueSynonyms'],
//         typeName: 'typeName',
//         typeParameters: {
//           typeParametersKey: 'typeParameters',
//         },
//       },
//       timeGranularity: 'timeGranularity',
//     }],
//     dataAggregation: {
//       datasetRowDateGranularity: 'datasetRowDateGranularity',
//       defaultDateColumnName: 'defaultDateColumnName',
//     },
//     datasetArn: 'datasetArn',
//     datasetDescription: 'datasetDescription',
//     datasetName: 'datasetName',
//     filters: [{
//       categoryFilter: {
//         categoryFilterFunction: 'categoryFilterFunction',
//         categoryFilterType: 'categoryFilterType',
//         constant: {
//           collectiveConstant: {
//             valueList: ['valueList'],
//           },
//           constantType: 'constantType',
//           singularConstant: 'singularConstant',
//         },
//         inverse: false,
//       },
//       dateRangeFilter: {
//         constant: {
//           constantType: 'constantType',
//           rangeConstant: {
//             maximum: 'maximum',
//             minimum: 'minimum',
//           },
//         },
//         inclusive: false,
//       },
//       filterClass: 'filterClass',
//       filterDescription: 'filterDescription',
//       filterName: 'filterName',
//       filterSynonyms: ['filterSynonyms'],
//       filterType: 'filterType',
//       numericEqualityFilter: {
//         aggregation: 'aggregation',
//         constant: {
//           constantType: 'constantType',
//           singularConstant: 'singularConstant',
//         },
//       },
//       numericRangeFilter: {
//         aggregation: 'aggregation',
//         constant: {
//           constantType: 'constantType',
//           rangeConstant: {
//             maximum: 'maximum',
//             minimum: 'minimum',
//           },
//         },
//         inclusive: false,
//       },
//       operandFieldName: 'operandFieldName',
//       relativeDateFilter: {
//         constant: {
//           constantType: 'constantType',
//           singularConstant: 'singularConstant',
//         },
//         relativeDateFilterFunction: 'relativeDateFilterFunction',
//         timeGranularity: 'timeGranularity',
//       },
//     }],
//     namedEntities: [{
//       definition: [{
//         fieldName: 'fieldName',
//         metric: {
//           aggregation: 'aggregation',
//           aggregationFunctionParameters: {
//             aggregationFunctionParametersKey: 'aggregationFunctionParameters',
//           },
//         },
//         propertyName: 'propertyName',
//         propertyRole: 'propertyRole',
//         propertyUsage: 'propertyUsage',
//       }],
//       entityDescription: 'entityDescription',
//       entityName: 'entityName',
//       entitySynonyms: ['entitySynonyms'],
//       semanticEntityType: {
//         subTypeName: 'subTypeName',
//         typeName: 'typeName',
//         typeParameters: {
//           typeParametersKey: 'typeParameters',
//         },
//       },
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-datasetmetadata.html
//
type CfnTopicPropsMixin_DatasetMetadataProperty struct {
	// The list of calculated field definitions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-datasetmetadata.html#cfn-quicksight-topic-datasetmetadata-calculatedfields
	//
	CalculatedFields interface{} `field:"optional" json:"calculatedFields" yaml:"calculatedFields"`
	// The list of column definitions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-datasetmetadata.html#cfn-quicksight-topic-datasetmetadata-columns
	//
	Columns interface{} `field:"optional" json:"columns" yaml:"columns"`
	// The definition of a data aggregation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-datasetmetadata.html#cfn-quicksight-topic-datasetmetadata-dataaggregation
	//
	DataAggregation interface{} `field:"optional" json:"dataAggregation" yaml:"dataAggregation"`
	// The Amazon Resource Name (ARN) of the dataset.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-datasetmetadata.html#cfn-quicksight-topic-datasetmetadata-datasetarn
	//
	DatasetArn *string `field:"optional" json:"datasetArn" yaml:"datasetArn"`
	// The description of the dataset.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-datasetmetadata.html#cfn-quicksight-topic-datasetmetadata-datasetdescription
	//
	DatasetDescription *string `field:"optional" json:"datasetDescription" yaml:"datasetDescription"`
	// The name of the dataset.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-datasetmetadata.html#cfn-quicksight-topic-datasetmetadata-datasetname
	//
	DatasetName *string `field:"optional" json:"datasetName" yaml:"datasetName"`
	// The list of filter definitions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-datasetmetadata.html#cfn-quicksight-topic-datasetmetadata-filters
	//
	Filters interface{} `field:"optional" json:"filters" yaml:"filters"`
	// The list of named entities definitions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-datasetmetadata.html#cfn-quicksight-topic-datasetmetadata-namedentities
	//
	NamedEntities interface{} `field:"optional" json:"namedEntities" yaml:"namedEntities"`
}

