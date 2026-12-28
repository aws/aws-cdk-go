package awscleanrooms


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   populationAnalysisJobParametersProperty := &PopulationAnalysisJobParametersProperty{
//   	AnalysisTemplateArn: jsii.String("analysisTemplateArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cleanrooms-intermediatetable-populationanalysisjobparameters.html
//
type CfnIntermediateTablePropsMixin_PopulationAnalysisJobParametersProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cleanrooms-intermediatetable-populationanalysisjobparameters.html#cfn-cleanrooms-intermediatetable-populationanalysisjobparameters-analysistemplatearn
	//
	AnalysisTemplateArn *string `field:"optional" json:"analysisTemplateArn" yaml:"analysisTemplateArn"`
}

