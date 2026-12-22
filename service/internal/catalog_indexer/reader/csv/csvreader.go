// Copyright 2024-2025 Diego Rodriguez Mancini
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package csvreader provides a reader for CSV files
// Converts CSV files into InputSchemas
package csvreader

import (
	"encoding/csv"
	"fmt"
	"io"
	"log/slog"
	"reflect"
	"slices"
	"strconv"

	"github.com/dirodriguezm/xmatch/service/internal/catalog_indexer/source"
)

var nullValues = []string{"", "NA", "N/A", "NULL", "NaN", "n/a", "null", "nan"}

type CsvReader[T any] struct {
	Header            []string
	FirstLineHeader   bool
	currentFileReader io.ReadCloser
	currentReader     *csv.Reader
	src               *source.Source
	batchSize         int
	opts              []CsvReaderOption[T]
}

func NewCsvReader[T any](src *source.Source, opts ...CsvReaderOption[T]) (*CsvReader[T], error) {
	currentFileReader, err := src.Next()
	if err != nil {
		return nil, fmt.Errorf("could not get next source: %w", err)
	}

	r := &CsvReader[T]{
		currentReader:     csv.NewReader(currentFileReader),
		currentFileReader: currentFileReader,
		src:               src,
		opts:              opts,
	}

	for _, opt := range opts {
		opt(r)
	}

	return r, nil
}

func (r *CsvReader[T]) ReadSingleFile(currentReader *csv.Reader) ([]T, error) {
	rows := make([]T, 0)

	// Read the header if not already read
	if r.Header == nil {
		header, err := currentReader.Read()
		if err != nil {
			return nil, fmt.Errorf("could not read header from csv: %w", err)
		}
		r.Header = header
	}

	// Read the rest of the file
	records, err := currentReader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("could not read all records from csv: %w", err)
	}

	// Transform data into the correct schema
	for _, record := range records {
		row := r.createRawRecord(record)
		rows = append(rows, row)
	}

	return rows, nil
}

func (r *CsvReader[T]) Read() ([]T, error) {
	rows := make([]T, 0)

	eof := false
	for !eof {
		currentRows, readErr := r.ReadSingleFile(r.currentReader)
		if readErr != nil {
			return nil, readErr
		}

		rows = append(rows, currentRows...)

		ioReader, err := r.src.Next()
		eof = err == io.EOF
		if err != nil && !eof {
			return nil, fmt.Errorf("could not get next source: %w", err)
		}

		closeErr := r.currentFileReader.Close()
		if closeErr != nil {
			slog.Error("could not close current file reader", "error", closeErr)
		}
		r.currentFileReader = ioReader
		r.currentReader = csv.NewReader(ioReader)
	}

	return rows, nil
}

func (r *CsvReader[T]) ReadBatchSingleFile(currentReader *csv.Reader, batchSize int) ([]T, error) {
	rows := make([]T, 0, batchSize)

	if r.Header == nil {
		header, err := currentReader.Read()
		if err != nil {
			return nil, fmt.Errorf("could not read header from csv: %w", err)
		}
		r.Header = header
	}

	for range batchSize {
		record, err := currentReader.Read()
		if err == io.EOF {
			return rows, err
		}
		if err != nil {
			return nil, err
		}

		row := r.createRawRecord(record)
		rows = append(rows, row)
	}

	return rows, nil
}

// ReadBatch reads a batch of records from the current CSV reader.
// It processes records in batches according to the BatchSize.
// If the end of the file is reached, it retrieves the next source if available.
// Returns the processed rows or an error, including EOF if the end of the last file is reached.
func (r *CsvReader[T]) ReadBatch() ([]T, error) {
	// Initialize the result slice. Right now, the last batch of a file could have
	// less than BatchSize rows. Maybe the slice could have a fixed size, but it's not too important currently.
	rows := make([]T, 0, r.batchSize)

	// Create CSV reader from file reader and read a batch
	currentRows, err := r.ReadBatchSingleFile(r.currentReader, r.batchSize)

	// If the error is EOF, we get the next reader from the Source.
	// And if there is no next reader, we return the rows we have so far.
	if err == io.EOF {
		rows = append(rows, currentRows...)
		if r.FirstLineHeader {
			r.Header = nil
		}

		var nextErr error
		ioReader, nextErr := r.src.Next()
		if nextErr != nil {
			return rows, nextErr // This error can potentially be EOF, handled by the caller.
		}

		err := r.currentFileReader.Close()
		if err != nil {
			slog.Error("could not close current file reader", "error", err)
		}
		r.currentFileReader = ioReader
		r.currentReader = csv.NewReader(ioReader)
		// We need to apply the options again, since the reader was reset
		for _, opt := range r.opts {
			opt(r)
		}
		return rows, nil
	}

	// If the error is not EOF, it's a real error.
	if err != nil {
		return nil, fmt.Errorf("could not read batch from csv: %w", err)
	}

	// Read batch successfully and more to read
	rows = append(rows, currentRows...)
	return rows, nil
}

func (r *CsvReader[T]) createRawRecord(record []string) T {
	schemaPtr := reflect.New(reflect.TypeFor[T]())
	if err := fillStructFromStrings(schemaPtr.Interface(), record); err != nil {
		panic(err)
	}
	return schemaPtr.Elem().Interface().(T)
}

func fillStructFromStrings(s any, values []string) error {
	v := reflect.ValueOf(s).Elem() // must be pointer to struct
	t := v.Type()

	if len(values) < v.NumField() {
		return fmt.Errorf("not enough values: got %d, need %d\nvalues: %s", len(values), v.NumField(), values)
	}

	for i := range v.NumField() {
		field := v.Field(i)
		if !field.CanSet() {
			continue
		}

		strVal := values[i]
		switch field.Kind() {
		case reflect.String:
			field.SetString(strVal)

		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if slices.Contains(nullValues, strVal) {
				continue
			}
			n, err := strconv.ParseInt(strVal, 10, 64)
			if err != nil {
				return fmt.Errorf("field %s: %w", t.Field(i).Name, err)
			}
			field.SetInt(n)

		case reflect.Float32, reflect.Float64:
			if slices.Contains(nullValues, strVal) {
				continue
			}
			f, err := strconv.ParseFloat(strVal, 64)
			if err != nil {
				return fmt.Errorf("field %s: %w", t.Field(i).Name, err)
			}
			field.SetFloat(f)

		case reflect.Bool:
			if slices.Contains(nullValues, strVal) {
				continue
			}
			b, err := strconv.ParseBool(strVal)
			if err != nil {
				return fmt.Errorf("field %s: %w", t.Field(i).Name, err)
			}
			field.SetBool(b)

		case reflect.Pointer:
			// Nullable column: a null value leaves the pointer nil.
			if slices.Contains(nullValues, strVal) {
				continue
			}
			elem := reflect.New(field.Type().Elem())
			if err := setScalarFromString(elem.Elem(), strVal); err != nil {
				return fmt.Errorf("field %s: %w", t.Field(i).Name, err)
			}
			field.Set(elem)
		}
	}

	return nil
}

// setScalarFromString parses a non-null CSV value into a string, integer,
// float or bool value. It backs the pointer fields of fillStructFromStrings.
func setScalarFromString(field reflect.Value, strVal string) error {
	switch field.Kind() {
	case reflect.String:
		field.SetString(strVal)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(strVal, 10, 64)
		if err != nil {
			return err
		}
		field.SetInt(n)
	case reflect.Float32, reflect.Float64:
		f, err := strconv.ParseFloat(strVal, 64)
		if err != nil {
			return err
		}
		field.SetFloat(f)
	case reflect.Bool:
		b, err := strconv.ParseBool(strVal)
		if err != nil {
			return err
		}
		field.SetBool(b)
	default:
		return fmt.Errorf("unsupported pointer element kind %s", field.Kind())
	}
	return nil
}

func (r *CsvReader[T]) Close() error {
	return r.currentFileReader.Close()
}
