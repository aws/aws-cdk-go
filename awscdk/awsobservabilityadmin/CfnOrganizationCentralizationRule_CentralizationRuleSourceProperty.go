package awsobservabilityadmin


// Configuration specifying the source of telemetry data to be centralized.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   centralizationRuleSourceProperty := &CentralizationRuleSourceProperty{
//   	Regions: &[]*string{
//   		jsii.String("regions"),
//   	},
//
//   	// the properties below are optional
//   	Scope: jsii.String("scope"),
//   	SourceLogsConfiguration: &SourceLogsConfigurationProperty{
//   		EncryptedLogGroupStrategy: jsii.String("encryptedLogGroupStrategy"),
//
//   		// the properties below are optional
//   		CentralizeWithDataProtection: jsii.String("centralizeWithDataProtection"),
//   		DataSourceSelectionCriteria: jsii.String("dataSourceSelectionCriteria"),
//   		LogGroupSelectionCriteria: jsii.String("logGroupSelectionCriteria"),
//   	},
//   	SourceMetricsConfiguration: &SourceMetricsConfigurationProperty{
//   		MetricsSelectionCriteria: jsii.String("metricsSelectionCriteria"),
//   	},
//   	SourceProfilesConfiguration: &SourceProfilesConfigurationProperty{
//   		ProfilesSelectionCriteria: jsii.String("profilesSelectionCriteria"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-organizationcentralizationrule-centralizationrulesource.html
//
type CfnOrganizationCentralizationRule_CentralizationRuleSourceProperty struct {
	// The list of source regions from which telemetry data should be centralized.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-organizationcentralizationrule-centralizationrulesource.html#cfn-observabilityadmin-organizationcentralizationrule-centralizationrulesource-regions
	//
	Regions *[]*string `field:"required" json:"regions" yaml:"regions"`
	// The organizational scope from which telemetry data should be centralized, specified using organization id, accounts or organizational unit ids.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-organizationcentralizationrule-centralizationrulesource.html#cfn-observabilityadmin-organizationcentralizationrule-centralizationrulesource-scope
	//
	Scope *string `field:"optional" json:"scope" yaml:"scope"`
	// Log specific configuration for centralization source log groups.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-organizationcentralizationrule-centralizationrulesource.html#cfn-observabilityadmin-organizationcentralizationrule-centralizationrulesource-sourcelogsconfiguration
	//
	SourceLogsConfiguration interface{} `field:"optional" json:"sourceLogsConfiguration" yaml:"sourceLogsConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-organizationcentralizationrule-centralizationrulesource.html#cfn-observabilityadmin-organizationcentralizationrule-centralizationrulesource-sourcemetricsconfiguration
	//
	SourceMetricsConfiguration interface{} `field:"optional" json:"sourceMetricsConfiguration" yaml:"sourceMetricsConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-organizationcentralizationrule-centralizationrulesource.html#cfn-observabilityadmin-organizationcentralizationrule-centralizationrulesource-sourceprofilesconfiguration
	//
	SourceProfilesConfiguration interface{} `field:"optional" json:"sourceProfilesConfiguration" yaml:"sourceProfilesConfiguration"`
}

