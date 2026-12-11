package awslex


// Specifications for the constituent sub slots and the expression for the composite slot.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   subSlotSettingProperty := &SubSlotSettingProperty{
//   	Expression: jsii.String("expression"),
//   	SlotSpecifications: map[string]interface{}{
//   		"slotSpecificationsKey": &SpecificationsProperty{
//   			SlotTypeId: jsii.String("slotTypeId"),
//   			SlotTypeName: jsii.String("slotTypeName"),
//   			ValueElicitationSetting: &SubSlotValueElicitationSettingProperty{
//   				DefaultValueSpecification: &SlotDefaultValueSpecificationProperty{
//   					DefaultValueList: &[]interface{}{
//   						&SlotDefaultValueProperty{
//   							DefaultValue: jsii.String("defaultValue"),
//   						},
//   					},
//   				},
//   				PromptSpecification: &PromptSpecificationProperty{
//   					AllowInterrupt: jsii.Boolean(false),
//   					MaxRetries: jsii.Number(123),
//   					MessageGroupsList: &[]interface{}{
//   						&MessageGroupProperty{
//   							Message: &MessageProperty{
//   								CustomPayload: &CustomPayloadProperty{
//   									Value: jsii.String("value"),
//   								},
//   								ImageResponseCard: &ImageResponseCardProperty{
//   									Buttons: &[]interface{}{
//   										&ButtonProperty{
//   											Text: jsii.String("text"),
//   											Value: jsii.String("value"),
//   										},
//   									},
//   									ImageUrl: jsii.String("imageUrl"),
//   									Subtitle: jsii.String("subtitle"),
//   									Title: jsii.String("title"),
//   								},
//   								PlainTextMessage: &PlainTextMessageProperty{
//   									Value: jsii.String("value"),
//   								},
//   								SsmlMessage: &SSMLMessageProperty{
//   									Value: jsii.String("value"),
//   								},
//   							},
//   							Variations: &[]interface{}{
//   								&MessageProperty{
//   									CustomPayload: &CustomPayloadProperty{
//   										Value: jsii.String("value"),
//   									},
//   									ImageResponseCard: &ImageResponseCardProperty{
//   										Buttons: &[]interface{}{
//   											&ButtonProperty{
//   												Text: jsii.String("text"),
//   												Value: jsii.String("value"),
//   											},
//   										},
//   										ImageUrl: jsii.String("imageUrl"),
//   										Subtitle: jsii.String("subtitle"),
//   										Title: jsii.String("title"),
//   									},
//   									PlainTextMessage: &PlainTextMessageProperty{
//   										Value: jsii.String("value"),
//   									},
//   									SsmlMessage: &SSMLMessageProperty{
//   										Value: jsii.String("value"),
//   									},
//   								},
//   							},
//   						},
//   					},
//   					MessageSelectionStrategy: jsii.String("messageSelectionStrategy"),
//   					PromptAttemptsSpecification: map[string]interface{}{
//   						"promptAttemptsSpecificationKey": &PromptAttemptSpecificationProperty{
//   							AllowedInputTypes: &AllowedInputTypesProperty{
//   								AllowAudioInput: jsii.Boolean(false),
//   								AllowDtmfInput: jsii.Boolean(false),
//   							},
//   							AllowInterrupt: jsii.Boolean(false),
//   							AudioAndDtmfInputSpecification: &AudioAndDTMFInputSpecificationProperty{
//   								AudioSpecification: &AudioSpecificationProperty{
//   									EndTimeoutMs: jsii.Number(123),
//   									MaxLengthMs: jsii.Number(123),
//   								},
//   								DtmfSpecification: &DTMFSpecificationProperty{
//   									DeletionCharacter: jsii.String("deletionCharacter"),
//   									EndCharacter: jsii.String("endCharacter"),
//   									EndTimeoutMs: jsii.Number(123),
//   									MaxLength: jsii.Number(123),
//   								},
//   								StartTimeoutMs: jsii.Number(123),
//   							},
//   							TextInputSpecification: &TextInputSpecificationProperty{
//   								StartTimeoutMs: jsii.Number(123),
//   							},
//   						},
//   					},
//   				},
//   				SampleUtterances: &[]interface{}{
//   					&SampleUtteranceProperty{
//   						Utterance: jsii.String("utterance"),
//   					},
//   				},
//   				WaitAndContinueSpecification: &WaitAndContinueSpecificationProperty{
//   					ContinueResponse: &ResponseSpecificationProperty{
//   						AllowInterrupt: jsii.Boolean(false),
//   						MessageGroupsList: &[]interface{}{
//   							&MessageGroupProperty{
//   								Message: &MessageProperty{
//   									CustomPayload: &CustomPayloadProperty{
//   										Value: jsii.String("value"),
//   									},
//   									ImageResponseCard: &ImageResponseCardProperty{
//   										Buttons: &[]interface{}{
//   											&ButtonProperty{
//   												Text: jsii.String("text"),
//   												Value: jsii.String("value"),
//   											},
//   										},
//   										ImageUrl: jsii.String("imageUrl"),
//   										Subtitle: jsii.String("subtitle"),
//   										Title: jsii.String("title"),
//   									},
//   									PlainTextMessage: &PlainTextMessageProperty{
//   										Value: jsii.String("value"),
//   									},
//   									SsmlMessage: &SSMLMessageProperty{
//   										Value: jsii.String("value"),
//   									},
//   								},
//   								Variations: &[]interface{}{
//   									&MessageProperty{
//   										CustomPayload: &CustomPayloadProperty{
//   											Value: jsii.String("value"),
//   										},
//   										ImageResponseCard: &ImageResponseCardProperty{
//   											Buttons: &[]interface{}{
//   												&ButtonProperty{
//   													Text: jsii.String("text"),
//   													Value: jsii.String("value"),
//   												},
//   											},
//   											ImageUrl: jsii.String("imageUrl"),
//   											Subtitle: jsii.String("subtitle"),
//   											Title: jsii.String("title"),
//   										},
//   										PlainTextMessage: &PlainTextMessageProperty{
//   											Value: jsii.String("value"),
//   										},
//   										SsmlMessage: &SSMLMessageProperty{
//   											Value: jsii.String("value"),
//   										},
//   									},
//   								},
//   							},
//   						},
//   					},
//   					IsActive: jsii.Boolean(false),
//   					StillWaitingResponse: &StillWaitingResponseSpecificationProperty{
//   						AllowInterrupt: jsii.Boolean(false),
//   						FrequencyInSeconds: jsii.Number(123),
//   						MessageGroupsList: &[]interface{}{
//   							&MessageGroupProperty{
//   								Message: &MessageProperty{
//   									CustomPayload: &CustomPayloadProperty{
//   										Value: jsii.String("value"),
//   									},
//   									ImageResponseCard: &ImageResponseCardProperty{
//   										Buttons: &[]interface{}{
//   											&ButtonProperty{
//   												Text: jsii.String("text"),
//   												Value: jsii.String("value"),
//   											},
//   										},
//   										ImageUrl: jsii.String("imageUrl"),
//   										Subtitle: jsii.String("subtitle"),
//   										Title: jsii.String("title"),
//   									},
//   									PlainTextMessage: &PlainTextMessageProperty{
//   										Value: jsii.String("value"),
//   									},
//   									SsmlMessage: &SSMLMessageProperty{
//   										Value: jsii.String("value"),
//   									},
//   								},
//   								Variations: &[]interface{}{
//   									&MessageProperty{
//   										CustomPayload: &CustomPayloadProperty{
//   											Value: jsii.String("value"),
//   										},
//   										ImageResponseCard: &ImageResponseCardProperty{
//   											Buttons: &[]interface{}{
//   												&ButtonProperty{
//   													Text: jsii.String("text"),
//   													Value: jsii.String("value"),
//   												},
//   											},
//   											ImageUrl: jsii.String("imageUrl"),
//   											Subtitle: jsii.String("subtitle"),
//   											Title: jsii.String("title"),
//   										},
//   										PlainTextMessage: &PlainTextMessageProperty{
//   											Value: jsii.String("value"),
//   										},
//   										SsmlMessage: &SSMLMessageProperty{
//   											Value: jsii.String("value"),
//   										},
//   									},
//   								},
//   							},
//   						},
//   						TimeoutInSeconds: jsii.Number(123),
//   					},
//   					WaitingResponse: &ResponseSpecificationProperty{
//   						AllowInterrupt: jsii.Boolean(false),
//   						MessageGroupsList: &[]interface{}{
//   							&MessageGroupProperty{
//   								Message: &MessageProperty{
//   									CustomPayload: &CustomPayloadProperty{
//   										Value: jsii.String("value"),
//   									},
//   									ImageResponseCard: &ImageResponseCardProperty{
//   										Buttons: &[]interface{}{
//   											&ButtonProperty{
//   												Text: jsii.String("text"),
//   												Value: jsii.String("value"),
//   											},
//   										},
//   										ImageUrl: jsii.String("imageUrl"),
//   										Subtitle: jsii.String("subtitle"),
//   										Title: jsii.String("title"),
//   									},
//   									PlainTextMessage: &PlainTextMessageProperty{
//   										Value: jsii.String("value"),
//   									},
//   									SsmlMessage: &SSMLMessageProperty{
//   										Value: jsii.String("value"),
//   									},
//   								},
//   								Variations: &[]interface{}{
//   									&MessageProperty{
//   										CustomPayload: &CustomPayloadProperty{
//   											Value: jsii.String("value"),
//   										},
//   										ImageResponseCard: &ImageResponseCardProperty{
//   											Buttons: &[]interface{}{
//   												&ButtonProperty{
//   													Text: jsii.String("text"),
//   													Value: jsii.String("value"),
//   												},
//   											},
//   											ImageUrl: jsii.String("imageUrl"),
//   											Subtitle: jsii.String("subtitle"),
//   											Title: jsii.String("title"),
//   										},
//   										PlainTextMessage: &PlainTextMessageProperty{
//   											Value: jsii.String("value"),
//   										},
//   										SsmlMessage: &SSMLMessageProperty{
//   											Value: jsii.String("value"),
//   										},
//   									},
//   								},
//   							},
//   						},
//   					},
//   				},
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-lex-bot-subslotsetting.html
//
type CfnBotPropsMixin_SubSlotSettingProperty struct {
	// The expression text for defining the constituent sub slots in the composite slot using logical AND and OR operators.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-lex-bot-subslotsetting.html#cfn-lex-bot-subslotsetting-expression
	//
	Expression *string `field:"optional" json:"expression" yaml:"expression"`
	// Specifications for the constituent sub slots of a composite slot.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-lex-bot-subslotsetting.html#cfn-lex-bot-subslotsetting-slotspecifications
	//
	SlotSpecifications interface{} `field:"optional" json:"slotSpecifications" yaml:"slotSpecifications"`
}

