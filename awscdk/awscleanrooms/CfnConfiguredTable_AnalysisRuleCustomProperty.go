package awscleanrooms


// A type of analysis rule that enables the table owner to approve custom SQL queries on their configured tables.
//
// It supports differential privacy.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   analysisRuleCustomProperty := &AnalysisRuleCustomProperty{
//   	AllowedAnalyses: &[]*string{
//   		jsii.String("allowedAnalyses"),
//   	},
//
//   	// the properties below are optional
//   	AdditionalAnalyses: jsii.String("additionalAnalyses"),
//   	AggregationThresholds: &[]interface{}{
//   		&AggregationThresholdProperty{
//   			AllowedAggregateExpressionType: jsii.String("allowedAggregateExpressionType"),
//   			IdentityColumns: &[]*string{
//   				jsii.String("identityColumns"),
//   			},
//   			MinimumIdentityCount: jsii.Number(123),
//   			Type: jsii.String("type"),
//
//   			// the properties below are optional
//   			OutputColumnThresholds: &[]interface{}{
//   				&OutputColumnThresholdProperty{
//   					MinimumIdentityCount: jsii.Number(123),
//   					OutputColumnName: jsii.String("outputColumnName"),
//   				},
//   			},
//   		},
//   	},
//   	AllowedAnalysisProviders: &[]*string{
//   		jsii.String("allowedAnalysisProviders"),
//   	},
//   	ComparisonControls: &ComparisonControlsProperty{
//   		AllowedColumnComparisonColumns: &[]*string{
//   			jsii.String("allowedColumnComparisonColumns"),
//   		},
//   		AllowedLiteralComparisonColumns: &[]*string{
//   			jsii.String("allowedLiteralComparisonColumns"),
//   		},
//   	},
//   	DifferentialPrivacy: &DifferentialPrivacyProperty{
//   		Columns: &[]interface{}{
//   			&DifferentialPrivacyColumnProperty{
//   				Name: jsii.String("name"),
//   			},
//   		},
//   	},
//   	DisallowedOutputColumns: &[]*string{
//   		jsii.String("disallowedOutputColumns"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cleanrooms-configuredtable-analysisrulecustom.html
//
type CfnConfiguredTable_AnalysisRuleCustomProperty struct {
	// The ARN of the analysis templates that are allowed by the custom analysis rule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cleanrooms-configuredtable-analysisrulecustom.html#cfn-cleanrooms-configuredtable-analysisrulecustom-allowedanalyses
	//
	AllowedAnalyses *[]*string `field:"required" json:"allowedAnalyses" yaml:"allowedAnalyses"`
	// An indicator as to whether additional analyses (such as AWS Clean Rooms ML) can be applied to the output of the direct query.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cleanrooms-configuredtable-analysisrulecustom.html#cfn-cleanrooms-configuredtable-analysisrulecustom-additionalanalyses
	//
	AdditionalAnalyses *string `field:"optional" json:"additionalAnalyses" yaml:"additionalAnalyses"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cleanrooms-configuredtable-analysisrulecustom.html#cfn-cleanrooms-configuredtable-analysisrulecustom-aggregationthresholds
	//
	AggregationThresholds interface{} `field:"optional" json:"aggregationThresholds" yaml:"aggregationThresholds"`
	// The IDs of the AWS accounts that are allowed to query by the custom analysis rule.
	//
	// Required when `allowedAnalyses` is `ANY_QUERY` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cleanrooms-configuredtable-analysisrulecustom.html#cfn-cleanrooms-configuredtable-analysisrulecustom-allowedanalysisproviders
	//
	AllowedAnalysisProviders *[]*string `field:"optional" json:"allowedAnalysisProviders" yaml:"allowedAnalysisProviders"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cleanrooms-configuredtable-analysisrulecustom.html#cfn-cleanrooms-configuredtable-analysisrulecustom-comparisoncontrols
	//
	ComparisonControls interface{} `field:"optional" json:"comparisonControls" yaml:"comparisonControls"`
	// The differential privacy configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cleanrooms-configuredtable-analysisrulecustom.html#cfn-cleanrooms-configuredtable-analysisrulecustom-differentialprivacy
	//
	DifferentialPrivacy interface{} `field:"optional" json:"differentialPrivacy" yaml:"differentialPrivacy"`
	// A list of columns that aren't allowed to be shown in the query output.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cleanrooms-configuredtable-analysisrulecustom.html#cfn-cleanrooms-configuredtable-analysisrulecustom-disallowedoutputcolumns
	//
	DisallowedOutputColumns *[]*string `field:"optional" json:"disallowedOutputColumns" yaml:"disallowedOutputColumns"`
}

