package awsbedrockagentcore


// The memory strategy.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   memoryStrategyProperty := &MemoryStrategyProperty{
//   	CustomMemoryStrategy: &CustomMemoryStrategyProperty{
//   		Name: jsii.String("name"),
//
//   		// the properties below are optional
//   		Configuration: &CustomConfigurationInputProperty{
//   			EpisodicOverride: &EpisodicOverrideProperty{
//   				Consolidation: &EpisodicOverrideConsolidationConfigurationInputProperty{
//   					AppendToPrompt: jsii.String("appendToPrompt"),
//   					ModelId: jsii.String("modelId"),
//   				},
//   				Extraction: &EpisodicOverrideExtractionConfigurationInputProperty{
//   					AppendToPrompt: jsii.String("appendToPrompt"),
//   					ModelId: jsii.String("modelId"),
//   				},
//   				Reflection: &EpisodicOverrideReflectionConfigurationInputProperty{
//   					AppendToPrompt: jsii.String("appendToPrompt"),
//   					ModelId: jsii.String("modelId"),
//
//   					// the properties below are optional
//   					MemoryRecordSchema: &MemoryRecordSchemaProperty{
//   						MetadataSchema: &[]interface{}{
//   							&MetadataSchemaEntryProperty{
//   								Key: jsii.String("key"),
//
//   								// the properties below are optional
//   								ExtractionConfig: &ExtractionConfigProperty{
//   									LlmExtractionConfig: &LlmExtractionConfigProperty{
//   										Definition: jsii.String("definition"),
//
//   										// the properties below are optional
//   										LlmExtractionInstruction: jsii.String("llmExtractionInstruction"),
//   										Validation: &ValidationProperty{
//   											NumberValidation: &NumberValidationProperty{
//   												MaxValue: jsii.Number(123),
//   												MinValue: jsii.Number(123),
//   											},
//   											StringListValidation: &StringListValidationProperty{
//   												AllowedValues: &[]*string{
//   													jsii.String("allowedValues"),
//   												},
//   												MaxItems: jsii.Number(123),
//   											},
//   											StringValidation: &StringValidationProperty{
//   												AllowedValues: &[]*string{
//   													jsii.String("allowedValues"),
//   												},
//   											},
//   										},
//   									},
//   								},
//   								ExtractionType: jsii.String("extractionType"),
//   								Type: jsii.String("type"),
//   							},
//   						},
//   					},
//   					Namespaces: &[]*string{
//   						jsii.String("namespaces"),
//   					},
//   					NamespaceTemplates: &[]*string{
//   						jsii.String("namespaceTemplates"),
//   					},
//   				},
//   			},
//   			SelfManagedConfiguration: &SelfManagedConfigurationProperty{
//   				HistoricalContextWindowSize: jsii.Number(123),
//   				InvocationConfiguration: &InvocationConfigurationInputProperty{
//   					PayloadDeliveryBucketName: jsii.String("payloadDeliveryBucketName"),
//   					TopicArn: jsii.String("topicArn"),
//   				},
//   				TriggerConditions: &[]interface{}{
//   					&TriggerConditionInputProperty{
//   						MessageBasedTrigger: &MessageBasedTriggerInputProperty{
//   							MessageCount: jsii.Number(123),
//   						},
//   						TimeBasedTrigger: &TimeBasedTriggerInputProperty{
//   							IdleSessionTimeout: jsii.Number(123),
//   						},
//   						TokenBasedTrigger: &TokenBasedTriggerInputProperty{
//   							TokenCount: jsii.Number(123),
//   						},
//   					},
//   				},
//   			},
//   			SemanticOverride: &SemanticOverrideProperty{
//   				Consolidation: &SemanticOverrideConsolidationConfigurationInputProperty{
//   					AppendToPrompt: jsii.String("appendToPrompt"),
//   					ModelId: jsii.String("modelId"),
//   				},
//   				Extraction: &SemanticOverrideExtractionConfigurationInputProperty{
//   					AppendToPrompt: jsii.String("appendToPrompt"),
//   					ModelId: jsii.String("modelId"),
//   				},
//   			},
//   			SummaryOverride: &SummaryOverrideProperty{
//   				Consolidation: &SummaryOverrideConsolidationConfigurationInputProperty{
//   					AppendToPrompt: jsii.String("appendToPrompt"),
//   					ModelId: jsii.String("modelId"),
//   				},
//   			},
//   			UserPreferenceOverride: &UserPreferenceOverrideProperty{
//   				Consolidation: &UserPreferenceOverrideConsolidationConfigurationInputProperty{
//   					AppendToPrompt: jsii.String("appendToPrompt"),
//   					ModelId: jsii.String("modelId"),
//   				},
//   				Extraction: &UserPreferenceOverrideExtractionConfigurationInputProperty{
//   					AppendToPrompt: jsii.String("appendToPrompt"),
//   					ModelId: jsii.String("modelId"),
//   				},
//   			},
//   		},
//   		CreatedAt: jsii.String("createdAt"),
//   		Description: jsii.String("description"),
//   		MemoryRecordSchema: &MemoryRecordSchemaProperty{
//   			MetadataSchema: &[]interface{}{
//   				&MetadataSchemaEntryProperty{
//   					Key: jsii.String("key"),
//
//   					// the properties below are optional
//   					ExtractionConfig: &ExtractionConfigProperty{
//   						LlmExtractionConfig: &LlmExtractionConfigProperty{
//   							Definition: jsii.String("definition"),
//
//   							// the properties below are optional
//   							LlmExtractionInstruction: jsii.String("llmExtractionInstruction"),
//   							Validation: &ValidationProperty{
//   								NumberValidation: &NumberValidationProperty{
//   									MaxValue: jsii.Number(123),
//   									MinValue: jsii.Number(123),
//   								},
//   								StringListValidation: &StringListValidationProperty{
//   									AllowedValues: &[]*string{
//   										jsii.String("allowedValues"),
//   									},
//   									MaxItems: jsii.Number(123),
//   								},
//   								StringValidation: &StringValidationProperty{
//   									AllowedValues: &[]*string{
//   										jsii.String("allowedValues"),
//   									},
//   								},
//   							},
//   						},
//   					},
//   					ExtractionType: jsii.String("extractionType"),
//   					Type: jsii.String("type"),
//   				},
//   			},
//   		},
//   		Namespaces: &[]*string{
//   			jsii.String("namespaces"),
//   		},
//   		NamespaceTemplates: &[]*string{
//   			jsii.String("namespaceTemplates"),
//   		},
//   		RecordExpiryDurationDays: jsii.Number(123),
//   		RecordExpirySpecification: &RecordExpirySpecificationProperty{
//   			RecordExpiryDurationDays: jsii.Number(123),
//   		},
//   		Status: jsii.String("status"),
//   		StrategyId: jsii.String("strategyId"),
//   		Type: jsii.String("type"),
//   		UpdatedAt: jsii.String("updatedAt"),
//   	},
//   	EpisodicMemoryStrategy: &EpisodicMemoryStrategyProperty{
//   		Name: jsii.String("name"),
//
//   		// the properties below are optional
//   		CreatedAt: jsii.String("createdAt"),
//   		Description: jsii.String("description"),
//   		MemoryRecordSchema: &MemoryRecordSchemaProperty{
//   			MetadataSchema: &[]interface{}{
//   				&MetadataSchemaEntryProperty{
//   					Key: jsii.String("key"),
//
//   					// the properties below are optional
//   					ExtractionConfig: &ExtractionConfigProperty{
//   						LlmExtractionConfig: &LlmExtractionConfigProperty{
//   							Definition: jsii.String("definition"),
//
//   							// the properties below are optional
//   							LlmExtractionInstruction: jsii.String("llmExtractionInstruction"),
//   							Validation: &ValidationProperty{
//   								NumberValidation: &NumberValidationProperty{
//   									MaxValue: jsii.Number(123),
//   									MinValue: jsii.Number(123),
//   								},
//   								StringListValidation: &StringListValidationProperty{
//   									AllowedValues: &[]*string{
//   										jsii.String("allowedValues"),
//   									},
//   									MaxItems: jsii.Number(123),
//   								},
//   								StringValidation: &StringValidationProperty{
//   									AllowedValues: &[]*string{
//   										jsii.String("allowedValues"),
//   									},
//   								},
//   							},
//   						},
//   					},
//   					ExtractionType: jsii.String("extractionType"),
//   					Type: jsii.String("type"),
//   				},
//   			},
//   		},
//   		Namespaces: &[]*string{
//   			jsii.String("namespaces"),
//   		},
//   		NamespaceTemplates: &[]*string{
//   			jsii.String("namespaceTemplates"),
//   		},
//   		RecordExpiryDurationDays: jsii.Number(123),
//   		RecordExpirySpecification: &RecordExpirySpecificationProperty{
//   			RecordExpiryDurationDays: jsii.Number(123),
//   		},
//   		ReflectionConfiguration: &EpisodicReflectionConfigurationInputProperty{
//   			MemoryRecordSchema: &MemoryRecordSchemaProperty{
//   				MetadataSchema: &[]interface{}{
//   					&MetadataSchemaEntryProperty{
//   						Key: jsii.String("key"),
//
//   						// the properties below are optional
//   						ExtractionConfig: &ExtractionConfigProperty{
//   							LlmExtractionConfig: &LlmExtractionConfigProperty{
//   								Definition: jsii.String("definition"),
//
//   								// the properties below are optional
//   								LlmExtractionInstruction: jsii.String("llmExtractionInstruction"),
//   								Validation: &ValidationProperty{
//   									NumberValidation: &NumberValidationProperty{
//   										MaxValue: jsii.Number(123),
//   										MinValue: jsii.Number(123),
//   									},
//   									StringListValidation: &StringListValidationProperty{
//   										AllowedValues: &[]*string{
//   											jsii.String("allowedValues"),
//   										},
//   										MaxItems: jsii.Number(123),
//   									},
//   									StringValidation: &StringValidationProperty{
//   										AllowedValues: &[]*string{
//   											jsii.String("allowedValues"),
//   										},
//   									},
//   								},
//   							},
//   						},
//   						ExtractionType: jsii.String("extractionType"),
//   						Type: jsii.String("type"),
//   					},
//   				},
//   			},
//   			Namespaces: &[]*string{
//   				jsii.String("namespaces"),
//   			},
//   			NamespaceTemplates: &[]*string{
//   				jsii.String("namespaceTemplates"),
//   			},
//   		},
//   		Status: jsii.String("status"),
//   		StrategyId: jsii.String("strategyId"),
//   		Type: jsii.String("type"),
//   		UpdatedAt: jsii.String("updatedAt"),
//   	},
//   	SemanticMemoryStrategy: &SemanticMemoryStrategyProperty{
//   		Name: jsii.String("name"),
//
//   		// the properties below are optional
//   		CreatedAt: jsii.String("createdAt"),
//   		Description: jsii.String("description"),
//   		MemoryRecordSchema: &MemoryRecordSchemaProperty{
//   			MetadataSchema: &[]interface{}{
//   				&MetadataSchemaEntryProperty{
//   					Key: jsii.String("key"),
//
//   					// the properties below are optional
//   					ExtractionConfig: &ExtractionConfigProperty{
//   						LlmExtractionConfig: &LlmExtractionConfigProperty{
//   							Definition: jsii.String("definition"),
//
//   							// the properties below are optional
//   							LlmExtractionInstruction: jsii.String("llmExtractionInstruction"),
//   							Validation: &ValidationProperty{
//   								NumberValidation: &NumberValidationProperty{
//   									MaxValue: jsii.Number(123),
//   									MinValue: jsii.Number(123),
//   								},
//   								StringListValidation: &StringListValidationProperty{
//   									AllowedValues: &[]*string{
//   										jsii.String("allowedValues"),
//   									},
//   									MaxItems: jsii.Number(123),
//   								},
//   								StringValidation: &StringValidationProperty{
//   									AllowedValues: &[]*string{
//   										jsii.String("allowedValues"),
//   									},
//   								},
//   							},
//   						},
//   					},
//   					ExtractionType: jsii.String("extractionType"),
//   					Type: jsii.String("type"),
//   				},
//   			},
//   		},
//   		Namespaces: &[]*string{
//   			jsii.String("namespaces"),
//   		},
//   		NamespaceTemplates: &[]*string{
//   			jsii.String("namespaceTemplates"),
//   		},
//   		RecordExpiryDurationDays: jsii.Number(123),
//   		RecordExpirySpecification: &RecordExpirySpecificationProperty{
//   			RecordExpiryDurationDays: jsii.Number(123),
//   		},
//   		Status: jsii.String("status"),
//   		StrategyId: jsii.String("strategyId"),
//   		Type: jsii.String("type"),
//   		UpdatedAt: jsii.String("updatedAt"),
//   	},
//   	SummaryMemoryStrategy: &SummaryMemoryStrategyProperty{
//   		Name: jsii.String("name"),
//
//   		// the properties below are optional
//   		CreatedAt: jsii.String("createdAt"),
//   		Description: jsii.String("description"),
//   		MemoryRecordSchema: &MemoryRecordSchemaProperty{
//   			MetadataSchema: &[]interface{}{
//   				&MetadataSchemaEntryProperty{
//   					Key: jsii.String("key"),
//
//   					// the properties below are optional
//   					ExtractionConfig: &ExtractionConfigProperty{
//   						LlmExtractionConfig: &LlmExtractionConfigProperty{
//   							Definition: jsii.String("definition"),
//
//   							// the properties below are optional
//   							LlmExtractionInstruction: jsii.String("llmExtractionInstruction"),
//   							Validation: &ValidationProperty{
//   								NumberValidation: &NumberValidationProperty{
//   									MaxValue: jsii.Number(123),
//   									MinValue: jsii.Number(123),
//   								},
//   								StringListValidation: &StringListValidationProperty{
//   									AllowedValues: &[]*string{
//   										jsii.String("allowedValues"),
//   									},
//   									MaxItems: jsii.Number(123),
//   								},
//   								StringValidation: &StringValidationProperty{
//   									AllowedValues: &[]*string{
//   										jsii.String("allowedValues"),
//   									},
//   								},
//   							},
//   						},
//   					},
//   					ExtractionType: jsii.String("extractionType"),
//   					Type: jsii.String("type"),
//   				},
//   			},
//   		},
//   		Namespaces: &[]*string{
//   			jsii.String("namespaces"),
//   		},
//   		NamespaceTemplates: &[]*string{
//   			jsii.String("namespaceTemplates"),
//   		},
//   		RecordExpiryDurationDays: jsii.Number(123),
//   		RecordExpirySpecification: &RecordExpirySpecificationProperty{
//   			RecordExpiryDurationDays: jsii.Number(123),
//   		},
//   		Status: jsii.String("status"),
//   		StrategyId: jsii.String("strategyId"),
//   		Type: jsii.String("type"),
//   		UpdatedAt: jsii.String("updatedAt"),
//   	},
//   	UserPreferenceMemoryStrategy: &UserPreferenceMemoryStrategyProperty{
//   		Name: jsii.String("name"),
//
//   		// the properties below are optional
//   		CreatedAt: jsii.String("createdAt"),
//   		Description: jsii.String("description"),
//   		MemoryRecordSchema: &MemoryRecordSchemaProperty{
//   			MetadataSchema: &[]interface{}{
//   				&MetadataSchemaEntryProperty{
//   					Key: jsii.String("key"),
//
//   					// the properties below are optional
//   					ExtractionConfig: &ExtractionConfigProperty{
//   						LlmExtractionConfig: &LlmExtractionConfigProperty{
//   							Definition: jsii.String("definition"),
//
//   							// the properties below are optional
//   							LlmExtractionInstruction: jsii.String("llmExtractionInstruction"),
//   							Validation: &ValidationProperty{
//   								NumberValidation: &NumberValidationProperty{
//   									MaxValue: jsii.Number(123),
//   									MinValue: jsii.Number(123),
//   								},
//   								StringListValidation: &StringListValidationProperty{
//   									AllowedValues: &[]*string{
//   										jsii.String("allowedValues"),
//   									},
//   									MaxItems: jsii.Number(123),
//   								},
//   								StringValidation: &StringValidationProperty{
//   									AllowedValues: &[]*string{
//   										jsii.String("allowedValues"),
//   									},
//   								},
//   							},
//   						},
//   					},
//   					ExtractionType: jsii.String("extractionType"),
//   					Type: jsii.String("type"),
//   				},
//   			},
//   		},
//   		Namespaces: &[]*string{
//   			jsii.String("namespaces"),
//   		},
//   		NamespaceTemplates: &[]*string{
//   			jsii.String("namespaceTemplates"),
//   		},
//   		RecordExpiryDurationDays: jsii.Number(123),
//   		RecordExpirySpecification: &RecordExpirySpecificationProperty{
//   			RecordExpiryDurationDays: jsii.Number(123),
//   		},
//   		Status: jsii.String("status"),
//   		StrategyId: jsii.String("strategyId"),
//   		Type: jsii.String("type"),
//   		UpdatedAt: jsii.String("updatedAt"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-memory-memorystrategy.html
//
type CfnMemory_MemoryStrategyProperty struct {
	// The memory strategy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-memory-memorystrategy.html#cfn-bedrockagentcore-memory-memorystrategy-custommemorystrategy
	//
	CustomMemoryStrategy interface{} `field:"optional" json:"customMemoryStrategy" yaml:"customMemoryStrategy"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-memory-memorystrategy.html#cfn-bedrockagentcore-memory-memorystrategy-episodicmemorystrategy
	//
	EpisodicMemoryStrategy interface{} `field:"optional" json:"episodicMemoryStrategy" yaml:"episodicMemoryStrategy"`
	// The memory strategy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-memory-memorystrategy.html#cfn-bedrockagentcore-memory-memorystrategy-semanticmemorystrategy
	//
	SemanticMemoryStrategy interface{} `field:"optional" json:"semanticMemoryStrategy" yaml:"semanticMemoryStrategy"`
	// The memory strategy summary.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-memory-memorystrategy.html#cfn-bedrockagentcore-memory-memorystrategy-summarymemorystrategy
	//
	SummaryMemoryStrategy interface{} `field:"optional" json:"summaryMemoryStrategy" yaml:"summaryMemoryStrategy"`
	// The memory strategy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-memory-memorystrategy.html#cfn-bedrockagentcore-memory-memorystrategy-userpreferencememorystrategy
	//
	UserPreferenceMemoryStrategy interface{} `field:"optional" json:"userPreferenceMemoryStrategy" yaml:"userPreferenceMemoryStrategy"`
}

