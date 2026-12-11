package awswisdom

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awswisdom/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates an Amazon Q in Connect AI Agent.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var annotations interface{}
//   var inputSchema interface{}
//   var inputSchemas interface{}
//   var mergeStrategy IMergeStrategy
//   var outputSchema interface{}
//   var outputSchemas interface{}
//
//   cfnAIAgentPropsMixin := awscdkcfnpropertymixins.Aws_wisdom.NewCfnAIAgentPropsMixin(&CfnAIAgentMixinProps{
//   	AssistantId: jsii.String("assistantId"),
//   	Configuration: &AIAgentConfigurationProperty{
//   		AnswerRecommendationAiAgentConfiguration: &AnswerRecommendationAIAgentConfigurationProperty{
//   			AnswerGenerationAiGuardrailId: jsii.String("answerGenerationAiGuardrailId"),
//   			AnswerGenerationAiPromptId: jsii.String("answerGenerationAiPromptId"),
//   			AssociationConfigurations: &[]interface{}{
//   				&AssociationConfigurationProperty{
//   					AssociationConfigurationData: &AssociationConfigurationDataProperty{
//   						KnowledgeBaseAssociationConfigurationData: &KnowledgeBaseAssociationConfigurationDataProperty{
//   							ContentTagFilter: &TagFilterProperty{
//   								AndConditions: &[]interface{}{
//   									&TagConditionProperty{
//   										Key: jsii.String("key"),
//   										Value: jsii.String("value"),
//   									},
//   								},
//   								OrConditions: &[]interface{}{
//   									&OrConditionProperty{
//   										AndConditions: &[]interface{}{
//   											&TagConditionProperty{
//   												Key: jsii.String("key"),
//   												Value: jsii.String("value"),
//   											},
//   										},
//   										TagCondition: &TagConditionProperty{
//   											Key: jsii.String("key"),
//   											Value: jsii.String("value"),
//   										},
//   									},
//   								},
//   								TagCondition: &TagConditionProperty{
//   									Key: jsii.String("key"),
//   									Value: jsii.String("value"),
//   								},
//   							},
//   							MaxResults: jsii.Number(123),
//   							OverrideKnowledgeBaseSearchType: jsii.String("overrideKnowledgeBaseSearchType"),
//   						},
//   					},
//   					AssociationId: jsii.String("associationId"),
//   					AssociationType: jsii.String("associationType"),
//   				},
//   			},
//   			IntentLabelingGenerationAiPromptId: jsii.String("intentLabelingGenerationAiPromptId"),
//   			Locale: jsii.String("locale"),
//   			QueryReformulationAiPromptId: jsii.String("queryReformulationAiPromptId"),
//   		},
//   		CaseSummarizationAiAgentConfiguration: &CaseSummarizationAIAgentConfigurationProperty{
//   			CaseSummarizationAiGuardrailId: jsii.String("caseSummarizationAiGuardrailId"),
//   			CaseSummarizationAiPromptId: jsii.String("caseSummarizationAiPromptId"),
//   			Locale: jsii.String("locale"),
//   		},
//   		EmailGenerativeAnswerAiAgentConfiguration: &EmailGenerativeAnswerAIAgentConfigurationProperty{
//   			AssociationConfigurations: &[]interface{}{
//   				&AssociationConfigurationProperty{
//   					AssociationConfigurationData: &AssociationConfigurationDataProperty{
//   						KnowledgeBaseAssociationConfigurationData: &KnowledgeBaseAssociationConfigurationDataProperty{
//   							ContentTagFilter: &TagFilterProperty{
//   								AndConditions: &[]interface{}{
//   									&TagConditionProperty{
//   										Key: jsii.String("key"),
//   										Value: jsii.String("value"),
//   									},
//   								},
//   								OrConditions: &[]interface{}{
//   									&OrConditionProperty{
//   										AndConditions: &[]interface{}{
//   											&TagConditionProperty{
//   												Key: jsii.String("key"),
//   												Value: jsii.String("value"),
//   											},
//   										},
//   										TagCondition: &TagConditionProperty{
//   											Key: jsii.String("key"),
//   											Value: jsii.String("value"),
//   										},
//   									},
//   								},
//   								TagCondition: &TagConditionProperty{
//   									Key: jsii.String("key"),
//   									Value: jsii.String("value"),
//   								},
//   							},
//   							MaxResults: jsii.Number(123),
//   							OverrideKnowledgeBaseSearchType: jsii.String("overrideKnowledgeBaseSearchType"),
//   						},
//   					},
//   					AssociationId: jsii.String("associationId"),
//   					AssociationType: jsii.String("associationType"),
//   				},
//   			},
//   			EmailGenerativeAnswerAiPromptId: jsii.String("emailGenerativeAnswerAiPromptId"),
//   			EmailQueryReformulationAiPromptId: jsii.String("emailQueryReformulationAiPromptId"),
//   			Locale: jsii.String("locale"),
//   		},
//   		EmailOverviewAiAgentConfiguration: &EmailOverviewAIAgentConfigurationProperty{
//   			EmailOverviewAiPromptId: jsii.String("emailOverviewAiPromptId"),
//   			Locale: jsii.String("locale"),
//   		},
//   		EmailResponseAiAgentConfiguration: &EmailResponseAIAgentConfigurationProperty{
//   			AssociationConfigurations: &[]interface{}{
//   				&AssociationConfigurationProperty{
//   					AssociationConfigurationData: &AssociationConfigurationDataProperty{
//   						KnowledgeBaseAssociationConfigurationData: &KnowledgeBaseAssociationConfigurationDataProperty{
//   							ContentTagFilter: &TagFilterProperty{
//   								AndConditions: &[]interface{}{
//   									&TagConditionProperty{
//   										Key: jsii.String("key"),
//   										Value: jsii.String("value"),
//   									},
//   								},
//   								OrConditions: &[]interface{}{
//   									&OrConditionProperty{
//   										AndConditions: &[]interface{}{
//   											&TagConditionProperty{
//   												Key: jsii.String("key"),
//   												Value: jsii.String("value"),
//   											},
//   										},
//   										TagCondition: &TagConditionProperty{
//   											Key: jsii.String("key"),
//   											Value: jsii.String("value"),
//   										},
//   									},
//   								},
//   								TagCondition: &TagConditionProperty{
//   									Key: jsii.String("key"),
//   									Value: jsii.String("value"),
//   								},
//   							},
//   							MaxResults: jsii.Number(123),
//   							OverrideKnowledgeBaseSearchType: jsii.String("overrideKnowledgeBaseSearchType"),
//   						},
//   					},
//   					AssociationId: jsii.String("associationId"),
//   					AssociationType: jsii.String("associationType"),
//   				},
//   			},
//   			EmailQueryReformulationAiPromptId: jsii.String("emailQueryReformulationAiPromptId"),
//   			EmailResponseAiPromptId: jsii.String("emailResponseAiPromptId"),
//   			Locale: jsii.String("locale"),
//   		},
//   		ManualSearchAiAgentConfiguration: &ManualSearchAIAgentConfigurationProperty{
//   			AnswerGenerationAiGuardrailId: jsii.String("answerGenerationAiGuardrailId"),
//   			AnswerGenerationAiPromptId: jsii.String("answerGenerationAiPromptId"),
//   			AssociationConfigurations: &[]interface{}{
//   				&AssociationConfigurationProperty{
//   					AssociationConfigurationData: &AssociationConfigurationDataProperty{
//   						KnowledgeBaseAssociationConfigurationData: &KnowledgeBaseAssociationConfigurationDataProperty{
//   							ContentTagFilter: &TagFilterProperty{
//   								AndConditions: &[]interface{}{
//   									&TagConditionProperty{
//   										Key: jsii.String("key"),
//   										Value: jsii.String("value"),
//   									},
//   								},
//   								OrConditions: &[]interface{}{
//   									&OrConditionProperty{
//   										AndConditions: &[]interface{}{
//   											&TagConditionProperty{
//   												Key: jsii.String("key"),
//   												Value: jsii.String("value"),
//   											},
//   										},
//   										TagCondition: &TagConditionProperty{
//   											Key: jsii.String("key"),
//   											Value: jsii.String("value"),
//   										},
//   									},
//   								},
//   								TagCondition: &TagConditionProperty{
//   									Key: jsii.String("key"),
//   									Value: jsii.String("value"),
//   								},
//   							},
//   							MaxResults: jsii.Number(123),
//   							OverrideKnowledgeBaseSearchType: jsii.String("overrideKnowledgeBaseSearchType"),
//   						},
//   					},
//   					AssociationId: jsii.String("associationId"),
//   					AssociationType: jsii.String("associationType"),
//   				},
//   			},
//   			Locale: jsii.String("locale"),
//   		},
//   		NoteTakingAiAgentConfiguration: &NoteTakingAIAgentConfigurationProperty{
//   			Locale: jsii.String("locale"),
//   			NoteTakingAiGuardrailId: jsii.String("noteTakingAiGuardrailId"),
//   			NoteTakingAiPromptId: jsii.String("noteTakingAiPromptId"),
//   		},
//   		OrchestrationAiAgentConfiguration: &OrchestrationAIAgentConfigurationProperty{
//   			ConnectInstanceArn: jsii.String("connectInstanceArn"),
//   			InputSchemas: &[]interface{}{
//   				inputSchemas,
//   			},
//   			Locale: jsii.String("locale"),
//   			MultiAgentConfigurations: &[]interface{}{
//   				&MultiAgentConfigurationProperty{
//   					DelegateAgentConfiguration: &DelegateAgentConfigurationProperty{
//   						AgentTarget: &AgentTargetProperty{
//   							AiAgentId: jsii.String("aiAgentId"),
//   							ApplicationId: jsii.String("applicationId"),
//   						},
//   						Instruction: &MultiAgentInstructionProperty{
//   							Examples: &[]*string{
//   								jsii.String("examples"),
//   							},
//   							Instruction: jsii.String("instruction"),
//   						},
//   					},
//   					HandoffAgentConfiguration: &HandoffAgentConfigurationProperty{
//   						AgentTarget: &AgentTargetProperty{
//   							AiAgentId: jsii.String("aiAgentId"),
//   							ApplicationId: jsii.String("applicationId"),
//   						},
//   						AudioStreamingEnabled: jsii.Boolean(false),
//   						ImmediateHandoff: jsii.Boolean(false),
//   						Instruction: &MultiAgentInstructionProperty{
//   							Examples: &[]*string{
//   								jsii.String("examples"),
//   							},
//   							Instruction: jsii.String("instruction"),
//   						},
//   					},
//   				},
//   			},
//   			OrchestrationAiGuardrailId: jsii.String("orchestrationAiGuardrailId"),
//   			OrchestrationAiPromptId: jsii.String("orchestrationAiPromptId"),
//   			OutputSchemas: &[]interface{}{
//   				outputSchemas,
//   			},
//   			ToolConfigurations: &[]interface{}{
//   				&ToolConfigurationProperty{
//   					Annotations: annotations,
//   					Description: jsii.String("description"),
//   					InputSchema: inputSchema,
//   					Instruction: &ToolInstructionProperty{
//   						Examples: &[]*string{
//   							jsii.String("examples"),
//   						},
//   						Instruction: jsii.String("instruction"),
//   					},
//   					OutputFilters: &[]interface{}{
//   						&ToolOutputFilterProperty{
//   							JsonPath: jsii.String("jsonPath"),
//   							OutputConfiguration: &ToolOutputConfigurationProperty{
//   								OutputVariableNameOverride: jsii.String("outputVariableNameOverride"),
//   								SessionDataNamespace: jsii.String("sessionDataNamespace"),
//   							},
//   						},
//   					},
//   					OutputSchema: outputSchema,
//   					OverrideInputValues: &[]interface{}{
//   						&ToolOverrideInputValueProperty{
//   							JsonPath: jsii.String("jsonPath"),
//   							Value: &ToolOverrideInputValueConfigurationProperty{
//   								Constant: &ToolOverrideConstantInputValueProperty{
//   									Type: jsii.String("type"),
//   									Value: jsii.String("value"),
//   								},
//   							},
//   						},
//   					},
//   					Title: jsii.String("title"),
//   					ToolId: jsii.String("toolId"),
//   					ToolName: jsii.String("toolName"),
//   					ToolType: jsii.String("toolType"),
//   					UserInteractionConfiguration: &UserInteractionConfigurationProperty{
//   						IsUserConfirmationRequired: jsii.Boolean(false),
//   					},
//   				},
//   			},
//   		},
//   		SelfServiceAiAgentConfiguration: &SelfServiceAIAgentConfigurationProperty{
//   			AssociationConfigurations: &[]interface{}{
//   				&AssociationConfigurationProperty{
//   					AssociationConfigurationData: &AssociationConfigurationDataProperty{
//   						KnowledgeBaseAssociationConfigurationData: &KnowledgeBaseAssociationConfigurationDataProperty{
//   							ContentTagFilter: &TagFilterProperty{
//   								AndConditions: &[]interface{}{
//   									&TagConditionProperty{
//   										Key: jsii.String("key"),
//   										Value: jsii.String("value"),
//   									},
//   								},
//   								OrConditions: &[]interface{}{
//   									&OrConditionProperty{
//   										AndConditions: &[]interface{}{
//   											&TagConditionProperty{
//   												Key: jsii.String("key"),
//   												Value: jsii.String("value"),
//   											},
//   										},
//   										TagCondition: &TagConditionProperty{
//   											Key: jsii.String("key"),
//   											Value: jsii.String("value"),
//   										},
//   									},
//   								},
//   								TagCondition: &TagConditionProperty{
//   									Key: jsii.String("key"),
//   									Value: jsii.String("value"),
//   								},
//   							},
//   							MaxResults: jsii.Number(123),
//   							OverrideKnowledgeBaseSearchType: jsii.String("overrideKnowledgeBaseSearchType"),
//   						},
//   					},
//   					AssociationId: jsii.String("associationId"),
//   					AssociationType: jsii.String("associationType"),
//   				},
//   			},
//   			SelfServiceAiGuardrailId: jsii.String("selfServiceAiGuardrailId"),
//   			SelfServiceAnswerGenerationAiPromptId: jsii.String("selfServiceAnswerGenerationAiPromptId"),
//   			SelfServicePreProcessingAiPromptId: jsii.String("selfServicePreProcessingAiPromptId"),
//   		},
//   	},
//   	Description: jsii.String("description"),
//   	Name: jsii.String("name"),
//   	Tags: map[string]*string{
//   		"tagsKey": jsii.String("tags"),
//   	},
//   	Type: jsii.String("type"),
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-aiagent.html
//
type CfnAIAgentPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnAIAgentMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnAIAgentPropsMixin
type jsiiProxy_CfnAIAgentPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnAIAgentPropsMixin) Props() *CfnAIAgentMixinProps {
	var returns *CfnAIAgentMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAIAgentPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::Wisdom::AIAgent`.
func NewCfnAIAgentPropsMixin(props *CfnAIAgentMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnAIAgentPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnAIAgentPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnAIAgentPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_wisdom.CfnAIAgentPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::Wisdom::AIAgent`.
func NewCfnAIAgentPropsMixin_Override(c CfnAIAgentPropsMixin, props *CfnAIAgentMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_wisdom.CfnAIAgentPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnAIAgentPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnAIAgentPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_wisdom.CfnAIAgentPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnAIAgentPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_wisdom.CfnAIAgentPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnAIAgentPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnAIAgentPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

