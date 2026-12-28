package awsquicksight

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsquicksight/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a new Q topic.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnTopicPropsMixin = new quicksight.CfnTopicPropsMixin({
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
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-topic.html
//
type CfnTopicPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnTopicMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnTopicPropsMixin
type jsiiProxy_CfnTopicPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnTopicPropsMixin) Props() *CfnTopicMixinProps {
	var returns *CfnTopicMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnTopicPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::QuickSight::Topic`.
func NewCfnTopicPropsMixin(props *CfnTopicMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnTopicPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnTopicPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnTopicPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_quicksight.CfnTopicPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::QuickSight::Topic`.
func NewCfnTopicPropsMixin_Override(c CfnTopicPropsMixin, props *CfnTopicMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_quicksight.CfnTopicPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnTopicPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnTopicPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_quicksight.CfnTopicPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnTopicPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_quicksight.CfnTopicPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnTopicPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnTopicPropsMixin) Supports(construct constructs.IConstruct) *bool {
	if err := c.validateSupportsParameters(construct); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		c,
		"supports",
		[]interface{}{construct},
		&returns,
	)

	return returns
}

