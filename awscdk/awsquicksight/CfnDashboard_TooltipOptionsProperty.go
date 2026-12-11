package awsquicksight


// The display options for the visual tooltip.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   tooltipOptionsProperty := &TooltipOptionsProperty{
//   	FieldBasedTooltip: &FieldBasedTooltipProperty{
//   		AggregationVisibility: jsii.String("aggregationVisibility"),
//   		TooltipFields: &[]interface{}{
//   			&TooltipItemProperty{
//   				ColumnTooltipItem: &ColumnTooltipItemProperty{
//   					Column: &ColumnIdentifierProperty{
//   						ColumnName: jsii.String("columnName"),
//
//   						// the properties below are optional
//   						DataSetIdentifier: jsii.String("dataSetIdentifier"),
//   						TopicIdentifier: jsii.String("topicIdentifier"),
//   					},
//
//   					// the properties below are optional
//   					Aggregation: &AggregationFunctionProperty{
//   						AttributeAggregationFunction: &AttributeAggregationFunctionProperty{
//   							SimpleAttributeAggregation: jsii.String("simpleAttributeAggregation"),
//   							ValueForMultipleValues: jsii.String("valueForMultipleValues"),
//   						},
//   						CategoricalAggregationFunction: jsii.String("categoricalAggregationFunction"),
//   						DateAggregationFunction: jsii.String("dateAggregationFunction"),
//   						NumericalAggregationFunction: &NumericalAggregationFunctionProperty{
//   							PercentileAggregation: &PercentileAggregationProperty{
//   								PercentileValue: jsii.Number(123),
//   							},
//   							SimpleNumericalAggregation: jsii.String("simpleNumericalAggregation"),
//   						},
//   					},
//   					Label: jsii.String("label"),
//   					TooltipTarget: jsii.String("tooltipTarget"),
//   					Visibility: jsii.String("visibility"),
//   				},
//   				FieldTooltipItem: &FieldTooltipItemProperty{
//   					FieldId: jsii.String("fieldId"),
//
//   					// the properties below are optional
//   					Label: jsii.String("label"),
//   					TooltipTarget: jsii.String("tooltipTarget"),
//   					Visibility: jsii.String("visibility"),
//   				},
//   			},
//   		},
//   		TooltipTitleType: jsii.String("tooltipTitleType"),
//   	},
//   	SelectedTooltipType: jsii.String("selectedTooltipType"),
//   	TooltipVisibility: jsii.String("tooltipVisibility"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tooltipoptions.html
//
type CfnDashboard_TooltipOptionsProperty struct {
	// The setup for the detailed tooltip.
	//
	// The tooltip setup is always saved. The display type is decided based on the tooltip type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tooltipoptions.html#cfn-quicksight-dashboard-tooltipoptions-fieldbasedtooltip
	//
	FieldBasedTooltip interface{} `field:"optional" json:"fieldBasedTooltip" yaml:"fieldBasedTooltip"`
	// The selected type for the tooltip. Choose one of the following options:.
	//
	// - `BASIC` : A basic tooltip.
	// - `DETAILED` : A detailed tooltip.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tooltipoptions.html#cfn-quicksight-dashboard-tooltipoptions-selectedtooltiptype
	//
	SelectedTooltipType *string `field:"optional" json:"selectedTooltipType" yaml:"selectedTooltipType"`
	// Determines whether or not the tooltip is visible.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tooltipoptions.html#cfn-quicksight-dashboard-tooltipoptions-tooltipvisibility
	//
	TooltipVisibility *string `field:"optional" json:"tooltipVisibility" yaml:"tooltipVisibility"`
}

