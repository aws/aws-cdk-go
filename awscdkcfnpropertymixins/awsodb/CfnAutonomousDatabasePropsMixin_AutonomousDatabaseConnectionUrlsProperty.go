package awsodb


// The connection URLs for the Autonomous Database.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   autonomousDatabaseConnectionUrlsProperty := &AutonomousDatabaseConnectionUrlsProperty{
//   	ApexUrl: jsii.String("apexUrl"),
//   	GraphStudioUrl: jsii.String("graphStudioUrl"),
//   	MachineLearningNotebookUrl: jsii.String("machineLearningNotebookUrl"),
//   	MongoDbUrl: jsii.String("mongoDbUrl"),
//   	OrdsUrl: jsii.String("ordsUrl"),
//   	SqlDevWebUrl: jsii.String("sqlDevWebUrl"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-autonomousdatabaseconnectionurls.html
//
type CfnAutonomousDatabasePropsMixin_AutonomousDatabaseConnectionUrlsProperty struct {
	// The Oracle Application Express (APEX) URL.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-autonomousdatabaseconnectionurls.html#cfn-odb-autonomousdatabase-autonomousdatabaseconnectionurls-apexurl
	//
	ApexUrl *string `field:"optional" json:"apexUrl" yaml:"apexUrl"`
	// The Graph Studio URL.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-autonomousdatabaseconnectionurls.html#cfn-odb-autonomousdatabase-autonomousdatabaseconnectionurls-graphstudiourl
	//
	GraphStudioUrl *string `field:"optional" json:"graphStudioUrl" yaml:"graphStudioUrl"`
	// The Machine Learning Notebook URL.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-autonomousdatabaseconnectionurls.html#cfn-odb-autonomousdatabase-autonomousdatabaseconnectionurls-machinelearningnotebookurl
	//
	MachineLearningNotebookUrl *string `field:"optional" json:"machineLearningNotebookUrl" yaml:"machineLearningNotebookUrl"`
	// The MongoDB API URL.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-autonomousdatabaseconnectionurls.html#cfn-odb-autonomousdatabase-autonomousdatabaseconnectionurls-mongodburl
	//
	MongoDbUrl *string `field:"optional" json:"mongoDbUrl" yaml:"mongoDbUrl"`
	// The Oracle REST Data Services (ORDS) URL.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-autonomousdatabaseconnectionurls.html#cfn-odb-autonomousdatabase-autonomousdatabaseconnectionurls-ordsurl
	//
	OrdsUrl *string `field:"optional" json:"ordsUrl" yaml:"ordsUrl"`
	// The SQL Developer Web URL.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-autonomousdatabaseconnectionurls.html#cfn-odb-autonomousdatabase-autonomousdatabaseconnectionurls-sqldevweburl
	//
	SqlDevWebUrl *string `field:"optional" json:"sqlDevWebUrl" yaml:"sqlDevWebUrl"`
}

